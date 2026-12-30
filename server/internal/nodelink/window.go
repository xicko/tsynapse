package nodelink

import (
	"context"
	"time"
)

const (
	TerminalWindow      = 64
	TerminalOutputAhead = 32
	TerminalFrameSize   = 8 << 10

	TerminalLifeAlone     = 24 * time.Hour
	TerminalLifeAtAPrompt = time.Hour
	LiveViewLifeAlone     = time.Hour

	LongestAnswer = 24 * time.Hour
)

type Window struct {
	unanswered chan struct{}
}

func NewWindow(size int) *Window {
	return &Window{unanswered: make(chan struct{}, size)}
}

func (w *Window) Acquire(ctx context.Context) error {
	select {
	case w.unanswered <- struct{}{}:
		return nil
	default:
	}
	select {
	case w.unanswered <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *Window) Release(count int) bool {
	for range count {
		select {
		case <-w.unanswered:
		default:
			return false
		}
	}
	return count >= 0
}
