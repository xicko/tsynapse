package cameras

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	statusReplaced websocket.StatusCode = 4001
	statusGone     websocket.StatusCode = 4004

	largestNotice = 4 << 10
	mostHeld      = 2 * nodelink.CameraPictureLimit
	writeTimeout  = 30 * time.Second
)

type screen struct {
	view       *view
	connection *websocket.Conn
	news       chan struct{}
	replaced   chan struct{}
	heard      atomic.Int64
	isDone     bool

	mutex sync.Mutex
	queue []message
	held  int
}

func (s *Service) stream(response http.ResponseWriter, request *http.Request) {
	caller, _ := identity.FromContext(request.Context())
	looking, err := s.find(chi.URLParam(request, "viewId"), func(open *view) bool {
		return caller.IsPerson() && open.viewer.Login == caller.Login && open.viewer.DeviceID == caller.DeviceID
	})
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		s.dependencies.Logger.Debug("accept a socket of a camera", "error", err)
		return
	}
	connection.SetReadLimit(largestNotice)
	arriving := &screen{view: looking, connection: connection, news: make(chan struct{}, 1), replaced: make(chan struct{})}
	looking.attach(arriving)
	arriving.serve(request.Context(), func(ctx context.Context) bool { return s.mayStay(ctx, looking) })
	looking.detach(arriving, arriving.isDone)
}

func (s *screen) put(shown message) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.held+len(shown.data) > mostHeld {
		return
	}
	s.queue = append(s.queue, shown)
	s.held += len(shown.data)
	poke.Send(s.news)
}

func (s *screen) take() []message {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	queued := s.queue
	s.queue, s.held = nil, 0
	return queued
}

func (s *screen) serve(ctx context.Context, mayStay func(context.Context) bool) {
	ctx, leave := context.WithCancel(ctx)
	defer leave()
	var group sync.WaitGroup
	group.Go(func() {
		defer leave()
		s.read(ctx)
	})
	group.Go(func() {
		defer leave()
		s.listen(ctx, mayStay)
	})
	s.write(ctx)
	leave()
	_ = s.connection.CloseNow()
	group.Wait()
}

func (s *screen) read(ctx context.Context) {
	for {
		kind, received, err := s.connection.Read(ctx)
		if err != nil {
			status := websocket.CloseStatus(err)
			s.isDone = status == websocket.StatusNormalClosure || status == websocket.StatusGoingAway
			return
		}
		s.heard.Store(clock.Now().UnixNano())
		if kind != websocket.MessageText || !s.view.hear(s, received) {
			_ = s.connection.Close(websocket.StatusPolicyViolation, "a message must acknowledge received bytes or change the quality")
			return
		}
	}
}

func (s *screen) write(ctx context.Context) {
	for {
		for _, shown := range s.take() {
			if s.send(ctx, shown) != nil {
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-s.replaced:
			_ = s.connection.Close(statusReplaced, "the camera was opened elsewhere")
			return
		case <-s.view.over:
			_ = s.connection.Close(statusGone, s.view.reason())
			return
		case <-s.news:
		}
	}
}

func (s *screen) send(ctx context.Context, shown message) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return s.connection.Write(ctx, shown.kind, shown.data)
}

func (s *screen) listen(ctx context.Context, mayStay func(context.Context) bool) {
	ticker := time.NewTicker(s.view.limits.ping)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if !mayStay(ctx) {
			s.view.stop(nodelink.CameraLeft)
			<-ctx.Done()
			return
		}
		s.put(message{kind: websocket.MessageBinary})
		waiting, cancel := context.WithTimeout(ctx, s.view.limits.silence)
		err := s.connection.Ping(waiting)
		cancel()
		if err != nil && clock.Since(time.Unix(0, s.heard.Load())) >= s.view.limits.silence {
			return
		}
	}
}
