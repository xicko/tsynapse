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

type waiters struct {
	mutex   sync.Mutex
	waiting map[uuid.UUID]map[chan struct{}]struct{}
}

func newWaiters() *waiters {
	return &waiters{waiting: map[uuid.UUID]map[chan struct{}]struct{}{}}
}

func (w *waiters) join(id uuid.UUID) (<-chan struct{}, func()) {
	woken := make(chan struct{}, 1)
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if w.waiting[id] == nil {
		w.waiting[id] = map[chan struct{}]struct{}{}
	}
	w.waiting[id][woken] = struct{}{}
	return woken, func() {
		w.mutex.Lock()
		defer w.mutex.Unlock()
		delete(w.waiting[id], woken)
		if len(w.waiting[id]) == 0 {
			delete(w.waiting, id)
		}
	}
}

func (w *waiters) present(id uuid.UUID) bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return len(w.waiting[id]) > 0
}

func (w *waiters) wake(id uuid.UUID) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	for woken := range w.waiting[id] {
		select {
		case woken <- struct{}{}:
		default:
		}
	}
}
