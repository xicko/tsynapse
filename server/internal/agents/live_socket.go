package agents

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/livetext"
)

const (
	statusNotShown websocket.StatusCode = 4004

	liveBeat      = 30 * time.Second
	livePatience  = 30 * time.Second
	liveHeartbeat = "heartbeat"
)

func (s *Service) showLive(response http.ResponseWriter, request *http.Request) {
	view, leave, err := s.openLive(request)
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	defer leave()
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		s.logger.Debug("accept a live socket", "error", err)
		return
	}
	defer func() { _ = connection.CloseNow() }()
	viewer := liveViewer{connection: connection, view: view, stopped: s.live.stopped}
	viewer.serve(connection.CloseRead(request.Context()))
}

func (s *Service) openLive(request *http.Request) (*liveView, func(), error) {
	if _, err := callerOf(request.Context()); err != nil {
		return nil, nil, err
	}
	sessionID, err := sessionIDFrom(&PathInput{SessionID: chi.URLParam(request, "sessionId")})
	if err != nil {
		return nil, nil, err
	}
	session, err := s.find(request.Context(), sessionID)
	if err != nil {
		return nil, nil, problem(err)
	}
	view, leave, isOpen := s.join(session)
	if !isOpen {
		return nil, nil, problem(errStopping)
	}
	return view, leave, nil
}

type liveViewer struct {
	connection *websocket.Conn
	view       *liveView
	stopped    <-chan struct{}
}

func (v liveViewer) serve(ctx context.Context) {
	var tests sync.WaitGroup
	defer tests.Wait()
	ctx, leave := context.WithCancel(ctx)
	defer leave()
	beat := time.NewTicker(liveBeat)
	defer beat.Stop()
	reader := v.view.board.Read(0)
	defer reader.Close()
	told, news := v.view.told, (<-chan struct{})(nil)
	for {
		select {
		case <-ctx.Done():
			return
		case <-v.stopped:
			_ = v.connection.Close(websocket.StatusGoingAway, "the hub is stopping")
			return
		case <-v.view.old:
			_ = v.connection.Close(statusNotShown, "tsynapse on this computer is too old to show what an agent writes")
			return
		case <-told:
			told, news = nil, reader.News()
		case <-news:
			if v.pass(ctx, reader) != nil {
				return
			}
		case <-beat.C:
			if v.send(ctx, livetext.Frame{Type: liveHeartbeat}) != nil {
				return
			}
			tests.Go(func() {
				if !v.answers(ctx) {
					leave()
				}
			})
		}
	}
}

func (v liveViewer) answers(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, livePatience)
	defer cancel()
	return v.connection.Ping(ctx) == nil
}

func (v liveViewer) pass(ctx context.Context, reader *livetext.Reader) error {
	frames, err := reader.Take(ctx)
	if err != nil {
		return err
	}
	for _, frame := range frames {
		if err := v.send(ctx, frame); err != nil {
			return err
		}
	}
	return nil
}

func (v liveViewer) send(ctx context.Context, frame livetext.Frame) error {
	message, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, livePatience)
	defer cancel()
	return v.connection.Write(ctx, websocket.MessageText, message)
}
