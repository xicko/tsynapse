package nodelink

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

const streamBuffer = 256

type Stream struct {
	id      string
	peer    *Peer
	inbound chan json.RawMessage
	done    chan struct{}
	once    sync.Once
	body    json.RawMessage
	err     error
}

func newStream(peer *Peer, id string) *Stream {
	return &Stream{id: id, peer: peer, inbound: make(chan json.RawMessage, streamBuffer), done: make(chan struct{})}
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
		return decode(body, value)
	default:
	}
	select {
	case body := <-s.inbound:
		return decode(body, value)
	case <-s.done:
		select {
		case body := <-s.inbound:
			return decode(body, value)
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
	case s.inbound <- body:
		return true
	default:
		return false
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
