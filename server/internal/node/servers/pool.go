package servers

import (
	"context"
	"sync"
	"time"
)

const (
	connectPatience = 12 * time.Second
	idleFor         = 2 * time.Minute
)

type Pool struct {
	connect func(ctx context.Context, server Server) (Session, error)

	mutex    sync.Mutex
	held     map[string]*held
	isClosed bool
}

type held struct {
	isReady chan struct{}
	session Session
	err     error
	uses    int
	idle    *time.Timer
}

func NewPool(connect func(ctx context.Context, server Server) (Session, error)) *Pool {
	return &Pool{connect: connect, held: map[string]*held{}}
}

func (p *Pool) Use(ctx context.Context, server Server) (session Session, done func(), err error) {
	one := p.enter(ctx, server)
	if one == nil {
		return nil, nil, ErrUnreachable
	}
	select {
	case <-one.isReady:
	case <-ctx.Done():
		p.leave(server.ID, one)
		return nil, nil, ErrUnreachable
	}
	if one.err != nil {
		p.leave(server.ID, one)
		return nil, nil, one.err
	}
	return one.session, sync.OnceFunc(func() { p.leave(server.ID, one) }), nil
}

func (p *Pool) enter(ctx context.Context, server Server) *held {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.isClosed {
		return nil
	}
	one := p.held[server.ID]
	if one == nil {
		one = &held{isReady: make(chan struct{})}
		p.held[server.ID] = one
		go p.open(context.WithoutCancel(ctx), server, one)
	}
	one.uses++
	if one.idle != nil {
		one.idle.Stop()
	}
	return one
}

func (p *Pool) open(ctx context.Context, server Server, one *held) {
	ctx, cancel := context.WithTimeout(ctx, connectPatience)
	defer cancel()
	one.session, one.err = p.connect(ctx, server)
	close(one.isReady)
	if one.err != nil {
		p.forget(server.ID, one)
		return
	}
	p.mutex.Lock()
	isWanted := p.held[server.ID] == one
	p.mutex.Unlock()
	if !isWanted {
		_ = one.session.Close()
		return
	}
	one.session.Wait()
	p.forget(server.ID, one)
}

func (p *Pool) leave(id string, one *held) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	one.uses--
	if one.uses == 0 && p.held[id] == one {
		one.idle = time.AfterFunc(idleFor, func() { p.closeIdle(id, one) })
	}
}

func (p *Pool) closeIdle(id string, one *held) {
	p.mutex.Lock()
	isIdle := one.uses == 0 && p.held[id] == one
	if isIdle {
		delete(p.held, id)
	}
	p.mutex.Unlock()
	if isIdle {
		one.end()
	}
}

func (p *Pool) forget(id string, one *held) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.held[id] == one {
		delete(p.held, id)
	}
}

func (o *held) end() {
	select {
	case <-o.isReady:
		if o.session != nil {
			_ = o.session.Close()
		}
	default:
	}
}

func (p *Pool) Drop(id string) {
	p.mutex.Lock()
	one := p.held[id]
	delete(p.held, id)
	p.mutex.Unlock()
	if one != nil {
		one.end()
	}
}

func (p *Pool) DropAll() {
	p.mutex.Lock()
	all := p.held
	p.held = map[string]*held{}
	p.mutex.Unlock()
	for _, one := range all {
		one.end()
	}
}

func (p *Pool) Close() {
	p.mutex.Lock()
	p.isClosed = true
	p.mutex.Unlock()
	p.DropAll()
}
