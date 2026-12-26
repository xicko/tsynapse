package terminals

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	waitingInput = 1 << 20
	inputSize    = 4 << 10
	smallestRoom = 64 << 10
	escape       = 0x1b
)

func (s *session) enter(ctx context.Context, author *viewer, message []byte) {
	for !s.queue(author, message) {
		select {
		case <-author.room:
			author.progress.Add(1)
		case <-s.running.Done():
			return
		case <-ctx.Done():
			return
		}
	}
}

func (s *session) queue(author *viewer, message []byte) (settled bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != author || len(message) == 0 {
		return true
	}
	if s.line == nil {
		author.promised = max(0, author.promised-len(message))
		notify(author.news)
		return true
	}
	if len(s.typed) >= waitingInput {
		return false
	}
	s.typed = append(s.typed, message...)
	s.wasTypedInto = s.wasTypedInto || message[0] != escape
	author.promised = max(0, author.promised-len(message))
	notify(s.input)
	return true
}

func (s *session) roomFor(author *viewer) int {
	room := waitingInput - len(s.typed) - author.promised
	if !author.allowance.limited() || room < smallestRoom {
		return 0
	}
	return room
}

func (s *session) promiseRoom(author *viewer) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer != author {
		return 0
	}
	room := s.roomFor(author)
	author.promised += room
	return room
}

func (s *session) resize(author *viewer, size windowSize) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.viewer == author {
		s.resized = &size
		notify(s.input)
	}
}

func (s *session) forwardInput(ctx context.Context, to *line) {
	for s.waitForInput(ctx) {
		if to.window.Acquire(ctx) != nil {
			return
		}
		if to.stream.Send(context.Background(), s.takeInput()) != nil {
			return
		}
	}
}

func (s *session) waitForInput(ctx context.Context) bool {
	for !s.hasInput() {
		select {
		case <-s.input:
		case <-ctx.Done():
			return false
		}
	}
	return ctx.Err() == nil
}

func (s *session) hasInput() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.resized != nil || len(s.typed) > 0
}

func (s *session) takeInput() nodelink.TerminalInput {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if size := s.resized; size != nil {
		s.resized = nil
		return nodelink.TerminalInput{Columns: size.Columns, Rows: size.Rows}
	}
	count := min(len(s.typed), inputSize)
	part := s.typed[:count:count]
	s.typed = s.typed[count:]
	if len(s.typed) == 0 {
		s.typed = nil
	}
	if s.viewer != nil {
		notify(s.viewer.room)
		if s.roomFor(s.viewer) > 0 {
			notify(s.viewer.news)
		}
	}
	return nodelink.TerminalInput{Data: part}
}

func notify(signal chan struct{}) {
	select {
	case signal <- struct{}{}:
	default:
	}
}
