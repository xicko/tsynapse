package files

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type leases struct {
	mutex sync.Mutex
	held  map[uuid.UUID]*lease
}

type lease struct {
	turn      chan struct{}
	claims    int
	interrupt context.CancelCauseFunc
}

func newLeases() *leases {
	return &leases{held: map[uuid.UUID]*lease{}}
}

func (l *leases) acquire(ctx context.Context, id uuid.UUID) (context.Context, func(), error) {
	claimed := l.claim(id)
	select {
	case claimed.turn <- struct{}{}:
	case <-ctx.Done():
		l.drop(id, claimed)
		return nil, nil, ctx.Err()
	}
	ctx, cancel := context.WithCancelCause(ctx)
	l.mutex.Lock()
	claimed.interrupt = cancel
	l.mutex.Unlock()
	return ctx, func() {
		l.mutex.Lock()
		claimed.interrupt = nil
		l.mutex.Unlock()
		cancel(nil)
		<-claimed.turn
		l.drop(id, claimed)
	}, nil
}

func (l *leases) claim(id uuid.UUID) *lease {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	claimed, found := l.held[id]
	if !found {
		claimed = &lease{turn: make(chan struct{}, 1)}
		l.held[id] = claimed
	}
	claimed.claims++
	return claimed
}

func (l *leases) drop(id uuid.UUID, claimed *lease) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	claimed.claims--
	if claimed.claims == 0 {
		delete(l.held, id)
	}
}

func (l *leases) interrupt(id uuid.UUID, cause error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if claimed, found := l.held[id]; found && claimed.interrupt != nil {
		claimed.interrupt(cause)
	}
}

func (l *leases) interruptAll(cause error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, claimed := range l.held {
		if claimed.interrupt != nil {
			claimed.interrupt(cause)
		}
	}
}
