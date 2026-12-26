package adb

import (
	"context"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	idleLimit    = 10 * time.Minute
	idleInterval = time.Minute
)

type openConnections struct {
	closing sync.Mutex

	mutex sync.Mutex
	used  map[string]time.Time
	held  map[string]int
}

func (o *openConnections) opened(serial string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.used == nil {
		o.used = map[string]time.Time{}
	}
	o.used[serial] = time.Now()
}

func (o *openConnections) use(serial string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if _, ours := o.used[serial]; ours {
		o.used[serial] = time.Now()
	}
}

func (o *openConnections) hold(serial string) (release func()) {
	o.closing.Lock()
	defer o.closing.Unlock()
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.held == nil {
		o.held = map[string]int{}
	}
	o.held[serial]++
	return sync.OnceFunc(func() {
		o.use(serial)
		o.mutex.Lock()
		defer o.mutex.Unlock()
		o.held[serial]--
		if o.held[serial] == 0 {
			delete(o.held, serial)
		}
	})
}

func (o *openConnections) takeIdle() []string {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	var idle []string
	for serial, used := range o.used {
		if o.held[serial] == 0 && clock.Since(used) >= idleLimit {
			idle = append(idle, serial)
			delete(o.used, serial)
		}
	}
	return idle
}

func (o *openConnections) areThere() bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return len(o.used) > 0 || len(o.held) > 0
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	var running sync.WaitGroup
	defer running.Wait()
	for _, views := range e.live {
		running.Go(func() { _ = views.Run(ctx, hub) })
	}
	if !e.isSimulated {
		e.phones.DismissLeftover(ctx)
		e.cables.DismissLeftover(ctx)
	}
	ticker := time.NewTicker(idleInterval)
	defer ticker.Stop()
	var failure string
	for {
		failure = e.leaveUsualServer(ctx, failure)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			e.closeIdle(ctx)
		}
	}
}

func (e *Executor) leaveUsualServer(ctx context.Context, failureBefore string) (failure string) {
	if e.isSimulated {
		return ""
	}
	err := e.usual.GoOn(ctx, e.cables.PortsInUse()...)
	if err == nil || ctx.Err() != nil {
		return ""
	}
	if err.Error() != failureBefore {
		e.logger.Warn("take the phones out of the usual adb server", "error", err)
	}
	return err.Error()
}

func (e *Executor) closeIdle(ctx context.Context) {
	e.closeUnused(ctx)
	e.phones.EndUnless(e.connections.areThere)
	e.cables.EndUnused(ctx)
}

func (e *Executor) closeUnused(ctx context.Context) {
	e.connections.closing.Lock()
	defer e.connections.closing.Unlock()
	for _, serial := range e.connections.takeIdle() {
		if _, err := e.control(ctx, listTimeout, "disconnect", serial); err != nil {
			e.connections.opened(serial)
			e.logger.Warn("close an adb connection that nobody uses", "error", err)
		}
	}
}
