package nodelink

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
)

const streamFrames = 256

type Stream struct {
	id      string
	method  string
	peer    *Peer
	inbound chan json.RawMessage
	backlog int64
	waiting atomic.Int64
	done    chan struct{}
	once    sync.Once
	body    json.RawMessage
	err     error
}

func newStream(peer *Peer, id string, backlog int) *Stream {
	return &Stream{
		id:      id,
		peer:    peer,
		inbound: make(chan json.RawMessage, streamFrames),
		backlog: int64(backlog),
		done:    make(chan struct{}),
	}
}

func (s *Stream) Send(ctx context.Context, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode stream data: %w", err)
	}
	select {
	case <-s.done:
		return s.closedError()
	default:
		return s.peer.write(ctx, frame{Kind: kindData, ID: s.id, Body: body})
	}
}

func (s *Stream) Receive(ctx context.Context, value any) error {
	select {
	case body := <-s.inbound:
		return s.read(body, value)
	default:
	}
	select {
	case body := <-s.inbound:
		return s.read(body, value)
	case <-s.done:
		select {
		case body := <-s.inbound:
			return s.read(body, value)
		default:
			return s.closedError()
		}
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Stream) Result(ctx context.Context, result any) error {
	select {
	case <-s.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	if s.err != nil {
		return s.err
	}
	return decode(s.body, result)
}

func (s *Stream) Close() {
	s.peer.cancel(s)
}

func (s *Stream) push(body json.RawMessage) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	if s.waiting.Add(int64(heldBy(body))) > s.backlog {
		return false
	}
	select {
	case s.inbound <- body:
		return true
	default:
		return false
	}
}

func (s *Stream) read(body json.RawMessage, value any) error {
	s.waiting.Add(-int64(heldBy(body)))
	return decode(body, value)
}

func (s *Stream) discard() {
	for {
		select {
		case <-s.inbound:
		default:
			return
		}
	}
}

func (s *Stream) finish(body json.RawMessage, err error) {
	s.once.Do(func() {
		s.body = body
		s.err = err
		close(s.done)
	})
}

func (s *Stream) closedError() error {
	if s.err != nil {
		return s.err
	}
	return ErrStreamEnded
}

func decode(body json.RawMessage, value any) error {
	if value == nil || len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, value); err != nil {
		return fmt.Errorf("decode link data: %w", err)
	}
	return nil
}
