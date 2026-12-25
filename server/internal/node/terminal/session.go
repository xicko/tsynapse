package terminal

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

const (
	readSize    = 4 << 10
	unreadLimit = 64 << 10
)

var errShellEnded = errors.New("the shell ended")

type typed struct {
	from *line
	data []byte
}

type session struct {
	id      string
	hub     string
	console console
	program string
	shows   *attachment
	usage   *usage
	uncount func()
	logger  *slog.Logger

	restored   int64
	isTakenUp  bool
	remembered time.Time

	alive     context.Context
	end       context.CancelCauseFunc
	room      chan struct{}
	input     chan struct{}
	over      chan struct{}
	forgotten chan struct{}

	mutex   sync.Mutex
	output  scrollback.History
	typed   []typed
	line    *line
	watched bool
	gap     bool
	exit    *int
	running string
	left    time.Time
	active  time.Time
}

func newSession(id, hub string, console console, usage *usage, logger *slog.Logger) *session {
	alive, end := context.WithCancelCause(context.Background())
	now := wallClock()
	created := &session{
		id:        id,
		hub:       hub,
		console:   console,
		usage:     usage,
		logger:    logger,
		alive:     alive,
		end:       end,
		room:      make(chan struct{}, 1),
		input:     make(chan struct{}, 1),
		over:      make(chan struct{}),
		forgotten: make(chan struct{}),
		watched:   id == "",
		left:      now,
		active:    now,
	}
	created.uncount = usage.open(!created.goesOn())
	return created
}

func (s *session) isKept() bool {
	return s.id != ""
}

func (s *session) goesOn() bool {
	_, goesOn := s.console.(enduring)
	return goesOn
}

func (s *session) live() {
	defer close(s.over)
	defer s.uncount()
	defer s.end(errShellEnded)
	var group sync.WaitGroup
	defer group.Wait()
	defer s.console.close()

	exited := make(chan int, 1)
	emptied := make(chan struct{})
	go func() { exited <- s.console.wait() }()
	go s.write()
	group.Go(func() {
		defer close(emptied)
		s.read()
	})
	select {
	case code := <-exited:
		s.endProcesses()
		select {
		case <-emptied:
			s.finish(code)
		case <-s.alive.Done():
		}
	case <-s.alive.Done():
		if !errors.Is(context.Cause(s.alive), errGoesOn) && s.endProcesses() {
			<-exited
		}
	}
}

func (s *session) endProcesses() bool {
	ended := s.console.end()
	if !ended {
		s.logger.Warn("some processes outlived their terminal")
	}
	return ended
}

func (s *session) finish(code int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.exit = &code
	s.running = ""
	s.active = wallClock()
	s.tell()
}

func (s *session) read() {
	for {
		s.waitForRoom()
		buffer := make([]byte, readSize)
		count, err := s.console.read(buffer)
		if count > 0 {
			s.usage.mark()
			s.keep(buffer[:count])
		}
		if err != nil {
			return
		}
	}
}

func (s *session) keep(output []byte) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.active = wallClock()
	s.output.Append(output)
	s.skipUnwatched()
	s.tell()
}

func (s *session) skipUnwatched() {
	if !s.watched && s.output.Skip() {
		s.gap = true
	}
}

func (s *session) waitForRoom() {
	for s.isFull() {
		select {
		case <-s.room:
		case <-s.alive.Done():
			return
		}
	}
}

func (s *session) isFull() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.watched && s.output.Unread() >= unreadLimit
}

func (s *session) tell() {
	if s.line != nil {
		notify(s.line.news)
	}
}

func (s *session) write() {
	for {
		next, found := s.nextInput()
		if found {
			s.console.write(next.data)
			next.from.acknowledge()
			continue
		}
		select {
		case <-s.input:
		case <-s.alive.Done():
			return
		}
	}
}

func (s *session) nextInput() (typed, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.typed) == 0 {
		return typed{}, false
	}
	next := s.typed[0]
	s.typed = s.typed[1:]
	return next, true
}

func (s *session) take(from *line, data []byte) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.line != from {
		return true
	}
	if len(s.typed) >= nodelink.TerminalWindow {
		return false
	}
	s.active = wallClock()
	s.typed = append(s.typed, typed{from: from, data: data})
	notify(s.input)
	return true
}

func (s *session) join(joining *line, after int64, watched bool) {
	s.mutex.Lock()
	replaced := s.line
	s.forgetInput(replaced)
	s.line = joining
	s.gap = !s.moveTo(after)
	s.setWatched(watched)
	s.mutex.Unlock()
	if replaced != nil {
		replaced.leave(errReplaced)
	}
}

func (s *session) moveTo(after int64) bool {
	if s.restored > 0 {
		after = max(0, after-s.restored)
		s.output.Shift(after, s.restored)
		s.restored = 0
	}
	return s.output.MoveTo(after)
}

func (s *session) part(leaving *line) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.line != leaving {
		return
	}
	s.line = nil
	s.forgetInput(leaving)
	s.setWatched(false)
}

func (s *session) forgetInput(of *line) {
	s.typed = slices.DeleteFunc(s.typed, func(waiting typed) bool { return waiting.from == of })
}

func (s *session) setWatched(watched bool) {
	if s.watched && !watched {
		s.left = wallClock()
	}
	s.watched = watched
	s.skipUnwatched()
	notify(s.room)
}

func (s *session) watch(by *line, watched bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.line != by {
		return
	}
	s.setWatched(watched)
	by.isAsked = by.isAsked || watched
	notify(by.news)
}

func notify(signal chan struct{}) {
	select {
	case signal <- struct{}{}:
	default:
	}
}

func wallClock() time.Time {
	return time.Now().Round(0)
}
