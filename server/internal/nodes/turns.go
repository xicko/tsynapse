package nodes

import (
	"context"
	"sync"
)

type turns struct {
	mutex   sync.Mutex
	devices map[string]chan struct{}
}

func newTurns() *turns {
	return &turns{devices: map[string]chan struct{}{}}
}

func (t *turns) take(ctx context.Context, deviceID string) (func(), error) {
	turn := t.of(deviceID)
	select {
	case turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		<-turn
		return nil, err
	}
	return func() { <-turn }, nil
}

func (t *turns) of(deviceID string) chan struct{} {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	turn, found := t.devices[deviceID]
	if !found {
		turn = make(chan struct{}, 1)
		t.devices[deviceID] = turn
	}
	return turn
}
