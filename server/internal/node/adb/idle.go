package adb

import (
	"context"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	idleLimit    = 10 * time.Minute
	idleInterval = time.Minute
)

type openConnections struct {
	mutex sync.Mutex
	used  map[string]time.Time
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

func (o *openConnections) takeIdle() []string {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	var idle []string
	for serial, used := range o.used {
		if time.Since(used) >= idleLimit {
			idle = append(idle, serial)
			delete(o.used, serial)
		}
	}
	return idle
}

func (e *Executor) Run(ctx context.Context, _ node.Caller) error {
	ticker := time.NewTicker(idleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			e.closeIdle(ctx)
		}
	}
}

func (e *Executor) closeIdle(ctx context.Context) {
	for _, serial := range e.connections.takeIdle() {
		if _, err := e.control(ctx, listTimeout, "disconnect", serial); err != nil {
			e.connections.opened(serial)
			e.logger.Warn("close an adb connection that nobody uses", "error", err)
		}
	}
}
