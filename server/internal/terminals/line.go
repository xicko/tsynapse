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

const (
	acknowledgeAfter   = nodelink.TerminalOutputAhead / 4
	longestProgramName = 40
)

type line struct {
	stream         *nodelink.Stream
	window         *nodelink.Window
	unacknowledged int
	awaited        int

	telling sync.Mutex
	watched bool
}

func newLine(stream *nodelink.Stream, watched bool) *line {
	return &line{stream: stream, window: nodelink.NewWindow(nodelink.TerminalWindow), watched: watched}
}

func (l *line) acknowledge(count int) {
	if l != nil && count > 0 {
		_ = l.stream.Send(context.Background(), nodelink.TerminalInput{Acknowledged: count})
	}
}

func (s *session) use(current *line) (nodelink.TerminalExit, error) {
	var forwarding sync.WaitGroup
	defer forwarding.Wait()
	ctx, stop := context.WithCancel(s.running)
	defer stop()
	defer context.AfterFunc(s.running, current.stream.Close)()
	forwarding.Go(func() { s.forwardInput(ctx, current) })
	exit, err := s.receive(current)
	if ended := context.Cause(s.running); ended != nil {
		return exit, ended
	}
	return exit, err
}

func (s *session) receive(from *line) (nodelink.TerminalExit, error) {
	defer from.stream.Close()
	for {
		var received nodelink.TerminalOutput
		err := from.stream.Receive(context.Background(), &received)
		if errors.Is(err, nodelink.ErrStreamEnded) {
			break
		}
		if err != nil {
			return nodelink.TerminalExit{}, err
		}
		if !s.accept(from, received) {
			return nodelink.TerminalExit{}, errProtocol
		}
	}
	var exit nodelink.TerminalExit
	err := from.stream.Result(context.Background(), &exit)
	return exit, err
}

func (s *session) accept(from *line, received nodelink.TerminalOutput) bool {
	if len(received.Data) > nodelink.TerminalFrameSize || !from.window.Release(received.Acknowledged) {
		return false
	}
	s.mutex.Lock()
	defer func() { from.acknowledge(s.unlockWithAcknowledgements()) }()
	if received.Running != nil {
		s.program = programName(*received.Running)
	}
	if received.Tmux != nil {
		s.tmux = tmuxOf(*received.Tmux)
	}
	if received.Kept != nil && !s.goOnAt(from, *received.Kept) {
		return false
	}
	if len(received.Data) == 0 {
		return true
	}
	s.output.Append(received.Data)
	if s.viewer == nil {
		s.output.Skip()
	}
	from.unacknowledged++
	s.tell()
	return from.unacknowledged <= nodelink.TerminalWindow
}

func (s *session) unlockWithAcknowledgements() int {
	defer s.mutex.Unlock()
	return s.takeAcknowledgements()
}

func (s *session) takeAcknowledgements() int {
	current := s.line
	if current == nil || s.output.Unread() > s.mostUnread() {
		return 0
	}
	due := current.unacknowledged - s.heldBack()
	if due < acknowledgeAfter {
		return 0
	}
	current.unacknowledged -= due
	return due
}

func (s *session) heldBack() int {
	useful := max(acknowledgeAfter, s.mostUnread()/nodelink.TerminalFrameSize)
	return max(0, nodelink.TerminalOutputAhead-useful)
}

func (s *session) mostUnread() int {
	if s.viewer == nil || !s.viewer.allowance.limited() {
		return scrollback.Size
	}
	return min(scrollback.Size, s.viewer.allowance.most())
}

func (s *session) goOnAt(from *line, place nodelink.TerminalPlace) bool {
	if place.From < 0 || place.Seen < 0 {
		return false
	}
	from.awaited = max(0, from.awaited-1)
	knowsNothing := s.output.End() == 0
	if place.From != s.output.End() || knowsNothing && place.Seen > s.output.Seen() {
		seen := s.output.Seen()
		if knowsNothing {
			seen = place.Seen
		}
		s.output.RestartAt(place.From, seen, place.Modes)
		if s.viewer != nil {
			s.viewer.isBehind = true
		}
	}
	s.tell()
	return true
}

func (s *session) position() (after int64, watched bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.output.End(), s.viewer != nil
}

func (s *session) join(joining *line, first nodelink.TerminalOutput) bool {
	s.mutex.Lock()
	s.line = joining
	s.awaySince = time.Time{}
	s.mutex.Unlock()
	return s.accept(joining, first)
}

func (s *session) lose(lost *line) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.line == lost {
		s.letInputGo()
		s.tell()
	}
}

func (s *session) letInputGo() {
	s.line = nil
	s.typed = nil
	if s.viewer != nil {
		poke.Send(s.viewer.room)
	}
}

func (s *session) markAway(now time.Time) (isNews bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.isAway() {
		return false
	}
	s.awaySince = now
	s.tell()
	return true
}

func (s *session) isUpToDate() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.line == nil || s.line.awaited == 0
}

func (s *session) tellWhetherWatched() {
	s.mutex.Lock()
	current := s.line
	s.mutex.Unlock()
	if current == nil || !s.isKept {
		return
	}
	current.telling.Lock()
	defer current.telling.Unlock()
	s.mutex.Lock()
	watched := s.viewer != nil
	isNews := watched != current.watched
	current.watched = watched
	if isNews && watched {
		current.awaited++
	}
	s.mutex.Unlock()
	if isNews {
		_ = current.stream.Send(context.Background(), nodelink.TerminalInput{Watched: &watched})
	}
}

func programName(reported string) string {
	return visible(reported, longestProgramName)
}
