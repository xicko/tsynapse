package terminals

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

var (
	errProtocol = errors.New("the computer broke the terminal protocol")
	errClosed   = errors.New("the terminal was closed")
	errStopping = errors.New("the hub is stopping")
	errNotUsed  = errors.New("the hub no longer uses terminals on this computer")
)

type ending struct {
	exitCode int
	lost     bool
}

type session struct {
	terminal  Terminal
	owner     string
	key       string
	openedBy  string
	openedTo  []string
	isKept    bool
	running   context.Context
	stop      context.CancelCauseFunc
	announced chan struct{}
	recorded  chan struct{}
	input     chan struct{}
	woken     chan struct{}

	mutex     sync.Mutex
	line      *line
	typed     []byte
	resized   *windowSize
	output    scrollback.History
	program   string
	tmux      *TerminalTmux
	ending    *ending
	viewer    *viewer
	removed   bool
	leftAt    time.Time
	awaySince time.Time
	closedBy  context.Context

	wasTypedInto bool
}

func newSession(terminal Terminal, owner string, isKept bool, now time.Time) *session {
	running, stop := context.WithCancelCause(context.Background())
	return &session{
		terminal:  terminal,
		owner:     owner,
		isKept:    isKept,
		running:   running,
		stop:      stop,
		announced: make(chan struct{}),
		recorded:  make(chan struct{}),
		input:     make(chan struct{}, 1),
		woken:     make(chan struct{}, 1),
		leftAt:    now,
		closedBy:  context.Background(),
	}
}

func (s *session) describe() Terminal {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	described := s.terminal
	described.OpenedBy = s.openedBy
	described.Running = s.program
	described.Tmux = s.tmux
	described.Away = s.isAway()
	described.Ended = s.ending != nil
	return described
}

func (s *session) isAt(nodeID string, by way) bool {
	return s.terminal.NodeID == nodeID && s.terminal.place().way() == by
}

func (s *session) isAway() bool {
	return !s.awaySince.IsZero()
}

func (s *session) conclude(exit nodelink.TerminalExit, err error) (hasViewer bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.ending = &ending{exitCode: exit.ExitCode, lost: err != nil}
	s.letInputGo()
	s.program = ""
	s.awaySince = time.Time{}
	s.tell()
	return s.viewer != nil
}

func (s *session) tell() {
	if s.viewer != nil {
		poke.Send(s.viewer.news)
	}
}

type step struct {
	notice any
	count  int
	ended  *ending
}

func (s *session) next(reader *viewer, buffer []byte) step {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != reader {
		return step{}
	}
	if reader.isBehind {
		reader.isBehind = false
		told := s.output.Rewind()
		if reader.allowance.limited() {
			return step{notice: replayNotice{Replay: replay(told)}}
		}
	}
	if away := s.isAway(); away != reader.knowsAway && reader.allowance.limited() {
		reader.knowsAway = away
		return step{notice: nodeNotice{Node: standing(away)}}
	}
	if s.output.Unread() > 0 {
		return step{count: s.output.Peek(buffer)}
	}
	return step{ended: s.ending}
}

func (s *session) delivered(reader *viewer, count int) {
	s.mutex.Lock()
	due := 0
	if s.viewer == reader && !reader.isBehind {
		s.output.Advance(count)
		s.output.MarkSeen()
		due = s.takeAcknowledgements()
	}
	current := s.line
	s.mutex.Unlock()
	current.acknowledge(due)
}

func (s *session) attach(arriving *viewer) (replaced *viewer, refusal *goodbye) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.removed {
		return nil, &goodbye{status: statusGone, reason: "the terminal was closed"}
	}
	if s.viewer != nil && !arriving.arrival.mayReplace(s.viewer.arrival) {
		return nil, &goodbye{status: statusReplaced, reason: "the terminal is open elsewhere"}
	}
	replaced = s.viewer
	s.viewer = arriving
	arriving.isBehind = true
	return replaced, nil
}

func (s *session) detach(leaving *viewer, now time.Time) {
	s.mutex.Lock()
	due := 0
	if s.viewer == leaving {
		s.viewer = nil
		s.leftAt = now
		s.output.Skip()
		due = s.takeAcknowledgements()
	}
	current := s.line
	s.mutex.Unlock()
	current.acknowledge(due)
}

func (s *session) isOverdue(now time.Time, limits limits) bool {
	if s.isAway() && now.Sub(s.awaySince) >= limits.alone {
		return true
	}
	switch {
	case s.viewer != nil:
		return false
	case s.ending != nil:
		return now.Sub(s.leftAt) >= limits.ended
	default:
		return !s.isKept && now.Sub(s.leftAt) >= limits.alone
	}
}

func (s *session) abandon(now time.Time, limits limits) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.removed || !s.isOverdue(now, limits) {
		return false
	}
	s.removed = true
	return true
}

func (s *session) isLost() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.ending != nil && s.ending.lost
}

func (s *session) whoClosed() context.Context {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.closedBy
}

func (s *session) end(closedBy context.Context, reason error, farewell goodbye) {
	s.mutex.Lock()
	s.closedBy = closedBy
	s.removed = true
	viewer := s.viewer
	s.mutex.Unlock()
	if viewer != nil {
		viewer.dismiss(farewell.status, farewell.reason)
	}
	s.stop(reason)
}
