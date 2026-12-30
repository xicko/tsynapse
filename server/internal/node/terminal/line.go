package terminal

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const acknowledgeAfter = nodelink.TerminalWindow / 4

var errReplaced = nodelink.Errorf(nodelink.CodeUnavailable, "a newer link shows this terminal")

type line struct {
	session  *session
	stream   *nodelink.Stream
	window   *nodelink.Window
	news     chan struct{}
	leave    context.CancelCauseFunc
	consumed atomic.Int64
	isAsked  bool
	told     string
	toldTmux nodelink.TmuxView
}

type step struct {
	frame    *nodelink.TerminalOutput
	hasData  bool
	exitCode *int
}

func (s *session) serve(ctx context.Context, stream *nodelink.Stream, after int64, watched bool) (any, error) {
	if s.goesOn() {
		node.LetRest(ctx)
	}
	ctx, leave := context.WithCancelCause(ctx)
	joined := &line{
		session: s,
		stream:  stream,
		window:  nodelink.NewWindow(nodelink.TerminalOutputAhead),
		news:    make(chan struct{}, 1),
		leave:   leave,
		isAsked: s.isKept(),
	}
	if !s.isKept() {
		joined.send(nodelink.TerminalOutput{})
	}
	s.join(joined, after, watched)
	var receiving sync.WaitGroup
	defer receiving.Wait()
	defer leave(nil)
	defer s.part(joined)
	defer context.AfterFunc(s.alive, func() {
		if reason := context.Cause(s.alive); !errors.Is(reason, errShellEnded) {
			leave(reason)
		}
	})()
	receiving.Go(func() { leave(joined.receive(ctx)) })
	exitCode, err := joined.forward(ctx)
	if err != nil {
		return nil, err
	}
	return nodelink.TerminalExit{ExitCode: exitCode}, nil
}

func (l *line) forward(ctx context.Context) (exitCode int, err error) {
	for {
		next := l.next()
		switch {
		case next.frame != nil:
			l.send(*next.frame)
			continue
		case next.exitCode != nil:
			return *next.exitCode, nil
		case next.hasData:
			if l.window.Acquire(ctx) != nil {
				return 0, context.Cause(ctx)
			}
			l.forwardData()
			continue
		}
		select {
		case <-l.news:
		case <-ctx.Done():
			return 0, context.Cause(ctx)
		}
	}
}

func (l *line) next() step {
	s := l.session
	s.mutex.Lock()
	defer s.mutex.Unlock()
	flows := s.watched || s.exit != nil
	switch {
	case l.isAsked || flows && s.gap && s.isKept():
		l.isAsked = false
		first := &nodelink.TerminalOutput{Kept: s.place(), Running: l.tellRunning()}
		if s.shows != nil {
			first.Tmux = l.tellTmux()
		}
		return step{frame: first}
	case s.isKept() && l.told != s.running:
		return step{frame: &nodelink.TerminalOutput{Running: l.tellRunning()}}
	case s.isKept() && s.shows != nil && l.toldTmux != s.shows.view:
		return step{frame: &nodelink.TerminalOutput{Tmux: l.tellTmux()}}
	case flows && s.output.Unread() > 0:
		return step{hasData: true}
	case flows && s.exit != nil:
		return step{exitCode: s.exit}
	default:
		return step{}
	}
}

func (l *line) tellRunning() *string {
	running := l.session.running
	l.told = running
	return &running
}

func (l *line) tellTmux() *nodelink.TmuxView {
	view := l.session.shows.view
	l.toldTmux = view
	return &view
}

func (s *session) place() *nodelink.TerminalPlace {
	place := &nodelink.TerminalPlace{Seen: s.output.Seen()}
	if s.gap {
		place.Modes = s.output.Modes()
		s.gap = false
	}
	place.From = s.output.Next()
	return place
}

func (l *line) forwardData() {
	s := l.session
	s.mutex.Lock()
	data := make([]byte, min(s.output.Unread(), nodelink.TerminalFrameSize))
	if s.watched || s.exit != nil {
		s.output.Peek(data)
		s.output.Advance(len(data))
	} else {
		data = nil
	}
	if s.watched {
		s.output.MarkSeen()
	}
	poke.Send(s.room)
	s.mutex.Unlock()
	if len(data) == 0 {
		l.window.Release(1)
		return
	}
	l.send(nodelink.TerminalOutput{Data: data})
}

func (l *line) receive(ctx context.Context) error {
	for {
		var input nodelink.TerminalInput
		if err := l.stream.Receive(ctx, &input); err != nil {
			return err
		}
		if err := l.obey(input); err != nil {
			l.session.end(err)
			return err
		}
	}
}

func (l *line) obey(input nodelink.TerminalInput) error {
	if !l.window.Release(input.Acknowledged) {
		return nodelink.Errorf(nodelink.CodeInvalid, "more output was acknowledged than was sent")
	}
	if input.Watched != nil && l.session.isKept() {
		l.session.watch(l, *input.Watched)
	}
	if input.Columns > 0 && input.Rows > 0 {
		l.session.console.resize(size{columns: input.Columns, rows: input.Rows})
		l.acknowledge()
	}
	if len(input.Data) == 0 {
		return nil
	}
	l.session.usage.mark()
	if !l.session.take(l, input.Data) {
		return nodelink.Errorf(nodelink.CodeInvalid, "more input was sent than this terminal accepts")
	}
	return nil
}

func (l *line) acknowledge() {
	if l.consumed.Add(1)%acknowledgeAfter == 0 {
		l.send(nodelink.TerminalOutput{Acknowledged: acknowledgeAfter})
	}
}

func (l *line) send(output nodelink.TerminalOutput) {
	_ = l.stream.Send(context.Background(), output)
}
