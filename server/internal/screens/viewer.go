package screens

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	messageLimit = 128 << 10
	queueLimit   = 8 << 20
	writeTimeout = 30 * time.Second
)

type clientNotice struct {
	Acknowledged int            `json:"acknowledged"`
	Quality      *ScreenQuality `json:"quality"`
	Dark         *bool          `json:"dark"`
	Again        bool           `json:"again"`
}

type viewer struct {
	session    *session
	connection *websocket.Conn
	limits     limits
	news       chan struct{}
	dismissal  chan farewell
	gone       chan struct{}
	heard      atomic.Int64
	isDone     bool

	mutex sync.Mutex
	queue []message
	held  int
}

func (s *Service) stream(response http.ResponseWriter, request *http.Request) {
	owner, err := ownerOf(request.Context())
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	shown, err := s.find(owner, chi.URLParam(request, "screenId"))
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		s.dependencies.Logger.Debug("accept a screen socket", "error", err)
		return
	}
	connection.SetReadLimit(messageLimit)
	arriving := &viewer{
		session:    shown,
		connection: connection,
		limits:     s.limits,
		news:       make(chan struct{}, 1),
		dismissal:  make(chan farewell, 1),
		gone:       make(chan struct{}),
	}
	defer close(arriving.gone)
	shown.attach(arriving)
	s.noteGuest(request.Context(), shown)
	arriving.serve(request.Context())
	shown.detach(arriving, arriving.isDone)
}

func (v *viewer) put(shown message) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.held+len(shown.data) > queueLimit {
		return
	}
	v.queue = append(v.queue, shown)
	v.held += len(shown.data)
	poke.Send(v.news)
}

func (v *viewer) takeQueue() []message {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	queued := v.queue
	v.queue, v.held = nil, 0
	return queued
}

func (v *viewer) dismiss(last farewell) {
	select {
	case v.dismissal <- last:
	default:
	}
}

func (v *viewer) serve(ctx context.Context) {
	ctx, leave := context.WithCancel(ctx)
	defer leave()
	v.heard.Store(time.Now().UnixNano())
	var group sync.WaitGroup
	group.Go(func() {
		defer leave()
		v.read(ctx)
	})
	group.Go(func() {
		defer leave()
		v.listen(ctx)
	})
	v.write(ctx)
	leave()
	_ = v.connection.CloseNow()
	group.Wait()
}

func (v *viewer) read(ctx context.Context) {
	for {
		kind, received, err := v.connection.Read(ctx)
		if err != nil {
			status := websocket.CloseStatus(err)
			v.isDone = status == websocket.StatusNormalClosure || status == websocket.StatusGoingAway
			return
		}
		v.heard.Store(time.Now().UnixNano())
		if kind == websocket.MessageBinary {
			v.session.tell(v, nodelink.ScreenInput{Control: received})
			continue
		}
		wanted, isValid := inputFrom(received)
		if !isValid {
			_ = v.connection.Close(websocket.StatusPolicyViolation, "a text frame must acknowledge received bytes or change how the screen is shown")
			return
		}
		v.session.tell(v, wanted)
	}
}

func inputFrom(text []byte) (nodelink.ScreenInput, bool) {
	var notice clientNotice
	if err := json.Unmarshal(text, &notice); err != nil || notice.Acknowledged < 0 {
		return nodelink.ScreenInput{}, false
	}
	input := nodelink.ScreenInput{Acknowledged: notice.Acknowledged, Dark: notice.Dark, Again: notice.Again}
	if notice.Quality != nil {
		quality := nodelink.ScreenQuality(*notice.Quality)
		if !quality.Valid() {
			return nodelink.ScreenInput{}, false
		}
		input.Quality = &quality
	}
	return input, true
}

func (v *viewer) write(ctx context.Context) {
	for {
		for _, shown := range v.takeQueue() {
			if v.send(ctx, shown) != nil {
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case last := <-v.dismissal:
			if last.notice != nil && v.send(ctx, textOf(last.notice)) != nil {
				return
			}
			_ = v.connection.Close(last.status, last.reason)
			return
		case <-v.news:
		}
	}
}

func (v *viewer) send(ctx context.Context, shown message) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return v.connection.Write(ctx, shown.kind, shown.data)
}

func (v *viewer) listen(ctx context.Context) {
	ticker := time.NewTicker(v.limits.ping)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			v.put(message{kind: websocket.MessageBinary})
			if !v.answers(ctx) {
				return
			}
		}
	}
}

func (v *viewer) answers(ctx context.Context) bool {
	waiting, cancel := context.WithTimeout(ctx, v.limits.silence)
	defer cancel()
	if v.connection.Ping(waiting) == nil {
		return true
	}
	return clock.Since(time.Unix(0, v.heard.Load())) < v.limits.silence
}
