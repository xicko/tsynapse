package terminals

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const acknowledgeAfter = nodelink.TerminalWindow / 4

var errProtocol = errors.New("the node broke the terminal protocol")

type ending struct {
	exitCode int
	lost     bool
}

type session struct {
	terminal Terminal
	owner    string
	stream   *nodelink.Stream
	window   *nodelink.Window
	running  context.Context
	stop     context.CancelFunc
	recorded chan struct{}
	input    chan struct{}

	mutex          sync.Mutex
	typed          []byte
	resized        *windowSize
	output         history
	unacknowledged int
	ending         *ending
	viewer         *viewer
	removed        bool
	visits         int
	expiry         *time.Timer
	closedBy       context.Context
}

func newSession(terminal Terminal, owner string, stream *nodelink.Stream) *session {
	running, stop := context.WithCancel(context.Background())
	return &session{
		terminal: terminal,
		owner:    owner,
		stream:   stream,
		window:   nodelink.NewWindow(nodelink.TerminalWindow),
		running:  running,
		stop:     stop,
		recorded: make(chan struct{}),
		input:    make(chan struct{}, 1),
		closedBy: context.Background(),
	}
}

func (s *session) follow() (closedBy context.Context, err error) {
	var forwarding sync.WaitGroup
	defer forwarding.Wait()
	defer s.stop()
	forwarding.Go(s.forwardInput)
	exit, err := s.receive()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.removed {
		return s.closedBy, nil
	}
	s.ending = &ending{exitCode: exit.ExitCode, lost: err != nil}
	s.tell()
	return s.closedBy, err
}

func (s *session) receive() (nodelink.TerminalExit, error) {
	defer s.stream.Close()
	for {
		var received nodelink.TerminalOutput
		err := s.stream.Receive(context.Background(), &received)
		if errors.Is(err, nodelink.ErrStreamEnded) {
			break
		}
		if err != nil {
			return nodelink.TerminalExit{}, err
		}
		if !s.accept(received) {
			return nodelink.TerminalExit{}, errProtocol
		}
	}
	var exit nodelink.TerminalExit
	err := s.stream.Result(context.Background(), &exit)
	return exit, err
}

func (s *session) accept(received nodelink.TerminalOutput) bool {
	if len(received.Data) > nodelink.TerminalFrameSize || !s.window.Release(received.Acknowledged) {
		return false
	}
	if len(received.Data) == 0 {
		return true
	}
	s.mutex.Lock()
	s.output.append(received.Data)
	s.unacknowledged++
	withinWindow := s.unacknowledged <= nodelink.TerminalWindow
	due := s.takeAcknowledgements()
	s.tell()
	s.mutex.Unlock()
	s.acknowledge(due)
	return withinWindow
}

func (s *session) takeAcknowledgements() int {
	if s.unacknowledged < acknowledgeAfter || s.output.unseen() > replaySize {
		return 0
	}
	due := s.unacknowledged
	s.unacknowledged = 0
	return due
}

func (s *session) acknowledge(count int) {
	if count > 0 {
		_ = s.stream.Send(context.Background(), nodelink.TerminalInput{Acknowledged: count})
	}
}

func (s *session) tell() {
	if s.viewer != nil {
		notify(s.viewer.news)
	}
}

func (s *session) next(reader *viewer, buffer []byte) (int, *ending) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != reader {
		return 0, nil
	}
	if s.output.unseen() > 0 {
		return s.output.peek(buffer), nil
	}
	return 0, s.ending
}

func (s *session) delivered(reader *viewer, count int) {
	s.mutex.Lock()
	due := 0
	if s.viewer == reader {
		s.output.advance(count)
		due = s.takeAcknowledgements()
	}
	s.mutex.Unlock()
	s.acknowledge(due)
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
	if s.expiry != nil {
		s.expiry.Stop()
	}
	replaced = s.viewer
	s.viewer = arriving
	s.visits++
	arriving.replay = s.output.rewind()
	return replaced, nil
}

func (s *session) detach(leaving *viewer, grace time.Duration, expire func()) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != leaving || s.removed {
		return
	}
	s.viewer = nil
	visits := s.visits
	s.expiry = time.AfterFunc(grace, func() {
		if s.abandon(visits) {
			expire()
		}
	})
}

func (s *session) abandon(visits int) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != nil || s.visits != visits || s.removed {
		return false
	}
	s.removed = true
	return true
}

func (s *session) end(closedBy context.Context, reason string) {
	s.mutex.Lock()
	s.closedBy = closedBy
	s.removed = true
	if s.expiry != nil {
		s.expiry.Stop()
	}
	viewer := s.viewer
	s.mutex.Unlock()
	if viewer != nil {
		viewer.dismiss(statusGone, reason)
	}
	s.stream.Close()
}
