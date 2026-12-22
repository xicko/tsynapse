package adb

import (
	"context"
	"sync"
)

type keyedLocks struct {
	mutex sync.Mutex
	held  map[string]chan struct{}
}

func newKeyedLocks() *keyedLocks {
	return &keyedLocks{held: map[string]chan struct{}{}}
}

func (l *keyedLocks) acquire(ctx context.Context, key string) (func(), error) {
	for {
		l.mutex.Lock()
		released, taken := l.held[key]
		if !taken {
			mine := make(chan struct{})
			l.held[key] = mine
			l.mutex.Unlock()
			return func() { l.release(key, mine) }, nil
		}
		l.mutex.Unlock()
		select {
		case <-released:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (l *keyedLocks) release(key string, mine chan struct{}) {
	l.mutex.Lock()
	delete(l.held, key)
	l.mutex.Unlock()
	close(mine)
}
