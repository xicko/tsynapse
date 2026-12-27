package news

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	mostInRequest = 100
	sendAgain     = 30 * time.Second
)

type telling[Item any] struct {
	send   func(ctx context.Context, items []Item) error
	isOver func(item Item) bool
	logger *slog.Logger

	wake    chan struct{}
	mutex   sync.Mutex
	waiting []Item
}

func newTelling[Item any](send func(context.Context, []Item) error, logger *slog.Logger) *telling[Item] {
	return &telling[Item]{send: send, isOver: func(Item) bool { return false }, logger: logger, wake: make(chan struct{}, 1)}
}

func (t *telling[Item]) add(items ...Item) {
	if len(items) == 0 {
		return
	}
	t.mutex.Lock()
	t.waiting = append(t.waiting, items...)
	t.waiting = slices.Delete(t.waiting, 0, max(0, len(t.waiting)-mostShown))
	t.mutex.Unlock()
	t.ring()
}

func (t *telling[Item]) ring() {
	poke.Send(t.wake)
}

func (t *telling[Item]) run(ctx context.Context) error {
	t.ring()
	for {
		if err := wait(ctx, t.wake); err != nil {
			return err
		}
		for lot := t.next(); len(lot) > 0; lot = t.next() {
			err := t.send(ctx, lot)
			if errors.Is(err, node.ErrUnknownPath) {
				err = nil
			}
			if err != nil {
				t.logger.Debug("the hub does not know yet what happened here", "error", err)
				time.AfterFunc(sendAgain, t.ring)
				break
			}
			t.done(len(lot))
		}
	}
}

func (t *telling[Item]) next() []Item {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.waiting = slices.DeleteFunc(t.waiting, t.isOver)
	return slices.Clone(t.waiting[:min(len(t.waiting), mostInRequest)])
}

func (t *telling[Item]) done(count int) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.waiting = slices.Delete(t.waiting, 0, min(count, len(t.waiting)))
}
