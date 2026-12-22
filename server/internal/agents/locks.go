package agents

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type locks struct {
	mutex sync.Mutex
	held  map[uuid.UUID]*lock
}

type lock struct {
	turn  chan struct{}
	users int
}

func newLocks() *locks {
	return &locks{held: map[uuid.UUID]*lock{}}
}

func (l *locks) acquire(ctx context.Context, id uuid.UUID) (func(), error) {
	l.mutex.Lock()
	entry := l.held[id]
	if entry == nil {
		entry = &lock{turn: make(chan struct{}, 1)}
		l.held[id] = entry
	}
	entry.users++
	l.mutex.Unlock()

	select {
	case entry.turn <- struct{}{}:
		return func() {
			<-entry.turn
			l.leave(id, entry)
		}, nil
	case <-ctx.Done():
		l.leave(id, entry)
		return nil, ctx.Err()
	}
}

func (l *locks) leave(id uuid.UUID, entry *lock) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	entry.users--
	if entry.users == 0 {
		delete(l.held, id)
	}
}
