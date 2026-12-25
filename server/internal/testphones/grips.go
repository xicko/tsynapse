package testphones

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type grip struct {
	turn  chan struct{}
	ended context.Context
	end   context.CancelFunc
	last  *view
}

type grips struct {
	mutex sync.Mutex
	held  map[uuid.UUID]*grip
}

func newGrips() *grips {
	return &grips{held: map[uuid.UUID]*grip{}}
}

func (g *grips) of(useID uuid.UUID) *grip {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if known := g.held[useID]; known != nil {
		return known
	}
	ended, end := context.WithCancel(context.Background())
	begun := &grip{turn: make(chan struct{}, 1), ended: ended, end: end}
	g.held[useID] = begun
	return begun
}

func (g *grips) loosen(useID uuid.UUID) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if known := g.held[useID]; known != nil {
		known.end()
		delete(g.held, useID)
	}
}

func (g *grip) hold(ctx context.Context) (context.Context, func(), error) {
	select {
	case g.turn <- struct{}{}:
	case <-g.ended.Done():
		return nil, nil, errNoPhone
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	holding, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(g.ended, cancel)
	return holding, func() {
		stop()
		cancel()
		<-g.turn
	}, nil
}

type bell struct {
	mutex sync.Mutex
	rung  chan struct{}
}

func newBell() *bell {
	return &bell{rung: make(chan struct{})}
}

func (b *bell) next() <-chan struct{} {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.rung
}

func (b *bell) ring() {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	close(b.rung)
	b.rung = make(chan struct{})
}
