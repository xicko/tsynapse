package screens

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	statusReplaced websocket.StatusCode = 4001
	statusGone     websocket.StatusCode = 4004
)

type farewell struct {
	status websocket.StatusCode
	reason string
	notice any
}

type problemNotice struct {
	Problem *huma.ErrorModel `json:"problem"`
}

type skippedNotice struct {
	Skipped bool `json:"skipped"`
}

type message struct {
	kind websocket.MessageType
	data []byte
}

type session struct {
	context   context.Context
	owner     string
	screen    Screen
	stream    *nodelink.Stream
	limits    limits
	living    context.Context
	stop      context.CancelCauseFunc
	announced chan struct{}
	recorded  chan struct{}
	told      chan struct{}

	mutex    sync.Mutex
	alone    *time.Timer
	viewer   *viewer
	early    []message
	wasSeen  bool
	farewell *farewell
}

func newSession(ctx context.Context, owner string, screen Screen, stream *nodelink.Stream, limits limits) *session {
	living, stop := context.WithCancelCause(ctx)
	return &session{
		context:   ctx,
		owner:     owner,
		screen:    screen,
		stream:    stream,
		limits:    limits,
		living:    living,
		stop:      stop,
		announced: make(chan struct{}),
		recorded:  make(chan struct{}),
		told:      make(chan struct{}, 1),
		alone:     time.AfterFunc(limits.unseen, func() { stop(errLeft) }),
	}
}

func (s *session) run() error {
	defer s.stop(nil)
	defer s.stream.Close()
	for {
		var output nodelink.ScreenOutput
		if err := s.stream.Receive(s.living, &output); err != nil {
			if ended := context.Cause(s.living); ended != nil {
				return ended
			}
			return err
		}
		if len(output.Packet) > 0 {
			s.show(message{kind: websocket.MessageBinary, data: output.Packet})
		}
		if output.Skipped {
			s.show(textOf(skippedNotice{Skipped: true}))
		}
	}
}

func (s *session) show(shown message) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	switch {
	case s.viewer != nil:
		s.viewer.put(shown)
	case !s.wasSeen:
		s.early = append(s.early, shown)
	}
}

func (s *session) attach(arriving *viewer) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.farewell != nil {
		arriving.dismiss(*s.farewell)
		notify(s.told)
		return
	}
	s.alone.Stop()
	if replaced := s.viewer; replaced != nil {
		replaced.dismiss(farewell{status: statusReplaced, reason: "the screen was opened elsewhere"})
		s.watched(false)
	}
	s.viewer = arriving
	for _, waiting := range s.early {
		arriving.put(waiting)
	}
	s.early = nil
	if s.wasSeen {
		s.watched(true)
	}
	s.wasSeen = true
}

func (s *session) detach(leaving *viewer, isDone bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != leaving {
		return
	}
	s.viewer = nil
	if isDone {
		s.stop(errClosed)
		return
	}
	s.watched(false)
	s.alone.Reset(s.limits.left)
}

func (s *session) watched(isWatched bool) {
	_ = s.stream.Send(s.living, nodelink.ScreenInput{Watched: &isWatched})
}

func (s *session) tell(from *viewer, input nodelink.ScreenInput) {
	s.mutex.Lock()
	isShown := s.viewer == from
	s.mutex.Unlock()
	if isShown {
		_ = s.stream.Send(s.living, input)
	}
}

func (s *session) conclude(err error) {
	last := farewellAfter(err)
	s.mutex.Lock()
	s.farewell = &last
	s.alone.Stop()
	viewer := s.viewer
	s.mutex.Unlock()
	if viewer != nil {
		viewer.dismiss(last)
		<-viewer.gone
		return
	}
	if last.notice == nil {
		return
	}
	select {
	case <-s.told:
	case <-time.After(s.limits.left):
	}
}

func farewellAfter(err error) farewell {
	switch {
	case errors.Is(err, errStopping):
		return farewell{status: websocket.StatusServiceRestart, reason: err.Error()}
	case errors.Is(err, errClosed), errors.Is(err, errLeft):
		return farewell{status: statusGone, reason: err.Error()}
	}
	var problem *huma.ErrorModel
	if !errors.As(core.NodeError(err), &problem) {
		problem = &huma.ErrorModel{Status: http.StatusBadGateway, Title: http.StatusText(http.StatusBadGateway), Detail: "the screen was lost"}
	}
	told := *problem
	told.Detail = httperror.BeginLarge(problem.Detail)
	return farewell{status: statusGone, reason: "the screen was lost", notice: problemNotice{Problem: &told}}
}

func textOf(notice any) message {
	encoded, err := json.Marshal(notice)
	if err != nil {
		return message{kind: websocket.MessageText, data: []byte("{}")}
	}
	return message{kind: websocket.MessageText, data: encoded}
}

func notify(channel chan struct{}) {
	select {
	case channel <- struct{}{}:
	default:
	}
}
