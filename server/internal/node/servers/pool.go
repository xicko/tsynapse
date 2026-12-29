package servers

import (
	"context"
	"maps"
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
	held     map[Server]*held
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
	return &Pool{connect: connect, held: map[Server]*held{}}
}

func (p *Pool) Use(ctx context.Context, server Server) (session Session, done func(), err error) {
	one := p.enter(ctx, server)
	if one == nil {
		return nil, nil, ErrUnreachable
	}
	select {
	case <-one.isReady:
	case <-ctx.Done():
		p.leave(server, one)
		return nil, nil, ErrUnreachable
	}
	if one.err != nil {
		p.leave(server, one)
		return nil, nil, one.err
	}
	return one.session, sync.OnceFunc(func() { p.leave(server, one) }), nil
}

func (p *Pool) enter(ctx context.Context, server Server) *held {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.isClosed {
		return nil
	}
	one := p.held[server]
	if one == nil {
		one = &held{isReady: make(chan struct{})}
		p.held[server] = one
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
		p.forget(server, one)
		return
	}
	p.mutex.Lock()
	isWanted := p.held[server] == one
	p.mutex.Unlock()
	if !isWanted {
		_ = one.session.Close()
		return
	}
	one.session.Wait()
	p.forget(server, one)
}

func (p *Pool) leave(server Server, one *held) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	one.uses--
	if one.uses == 0 && p.held[server] == one {
		one.idle = time.AfterFunc(idleFor, func() { p.closeIdle(server, one) })
	}
}

func (p *Pool) closeIdle(server Server, one *held) {
	p.mutex.Lock()
	isIdle := one.uses == 0 && p.held[server] == one
	if isIdle {
		delete(p.held, server)
	}
	p.mutex.Unlock()
	if isIdle {
		one.end()
	}
}

func (p *Pool) forget(server Server, one *held) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.held[server] == one {
		delete(p.held, server)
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
	p.end(func(server Server) bool { return server.ID == id })
}

func (p *Pool) DropAll() {
	p.end(func(Server) bool { return true })
}

func (p *Pool) end(isMeant func(server Server) bool) {
	var ended []*held
	p.mutex.Lock()
	maps.DeleteFunc(p.held, func(server Server, one *held) bool {
		if !isMeant(server) {
			return false
		}
		ended = append(ended, one)
		return true
	})
	p.mutex.Unlock()
	for _, one := range ended {
		one.end()
	}
}

func (p *Pool) Close() {
	p.mutex.Lock()
	p.isClosed = true
	p.mutex.Unlock()
	p.DropAll()
}
