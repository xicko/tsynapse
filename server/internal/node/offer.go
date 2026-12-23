package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	checkPatience = 5 * time.Second
	firstRecheck  = 2 * time.Second
	checkInterval = time.Minute

	failuresUntilOff = 2
)

var errUndecided = errors.New("the check does not finish, this computer may be waiting for an answer on its screen")

type checker interface {
	Check(ctx context.Context) error
}

type watcher interface {
	Watch(ctx context.Context)
}

type closer interface {
	Close()
}

type optional interface {
	SwitchedOff()
}

type finalError struct{ error }

func (e finalError) Unwrap() error {
	return e.error
}

func Final(reason error) error {
	if reason == nil {
		return nil
	}
	return finalError{reason}
}

type offer struct {
	executor Executor
	logger   *slog.Logger
	changed  func()

	mutex    sync.Mutex
	works    bool
	obstacle error
	failures int
	current  *check

	prepared chan struct{}
}

type check struct {
	decided  chan struct{}
	finished chan struct{}
	once     sync.Once
	final    bool
}

func (c *check) decide() {
	c.once.Do(func() { close(c.decided) })
}

func newOffer(executor Executor, logger *slog.Logger, changed func()) *offer {
	return &offer{executor: executor, logger: logger, changed: changed, prepared: make(chan struct{})}
}

func (o *offer) check(ctx context.Context) *check {
	started := &check{decided: make(chan struct{}), finished: make(chan struct{})}
	o.mutex.Lock()
	o.current = started
	o.mutex.Unlock()
	overdue := time.AfterFunc(checkPatience, func() { o.wait(started) })
	go func() {
		defer close(started.finished)
		defer started.decide()
		defer overdue.Stop()
		err := o.examine(ctx)
		if ctx.Err() == nil {
			started.final = errors.As(err, &finalError{})
			o.conclude(started, err)
		}
	}()
	return started
}

func (o *offer) examine(ctx context.Context) error {
	if !o.isPrepared() {
		return o.executor.Available(ctx)
	}
	if lasting, canTell := o.executor.(checker); canTell {
		return lasting.Check(ctx)
	}
	return nil
}

func (o *offer) isPrepared() bool {
	select {
	case <-o.prepared:
		return true
	default:
		return false
	}
}

func (o *offer) wait(late *check) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.current == late && !o.isPrepared() {
		o.turnOff(errUndecided)
	}
	late.decide()
}

func (o *offer) conclude(ended *check, err error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.current == ended {
		o.current = nil
	}
	if err == nil {
		o.failures = 0
		o.turnOn()
		return
	}
	o.failures++
	if !o.works || o.failures >= failuresUntilOff {
		o.turnOff(err)
	}
}

func (o *offer) turnOn() {
	if o.works {
		return
	}
	if o.obstacle != nil {
		o.logger.Info("a capability is on again", "capability", o.executor.Capability())
	}
	o.works, o.obstacle = true, nil
	if !o.isPrepared() {
		close(o.prepared)
	}
	o.changed()
}

func (o *offer) turnOff(reason error) {
	if o.obstacle != nil && o.obstacle.Error() == reason.Error() {
		return
	}
	o.logger.Warn("a capability is off", "capability", o.executor.Capability(), "reason", brief(reason))
	o.works, o.obstacle = false, reason
	o.changed()
}

func (o *offer) state() (works bool, obstacle error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if !o.works && o.obstacle == nil {
		return false, errUndecided
	}
	return o.works, o.obstacle
}

func (o *offer) follow(ctx context.Context, running *check) {
	delay := firstRecheck
	for {
		select {
		case <-ctx.Done():
			return
		case <-running.finished:
		}
		if running.final {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, checkInterval)
		running = o.check(ctx)
	}
}

func (o *offer) watch(ctx context.Context) {
	running, watches := o.executor.(watcher)
	if !watches {
		return
	}
	select {
	case <-ctx.Done():
	case <-o.prepared:
		running.Watch(ctx)
	}
}

func (o *offer) close() {
	if running, holds := o.executor.(closer); holds && o.isPrepared() {
		running.Close()
	}
}

func (o *offer) handlers(hub Caller) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{}
	for method, handle := range o.executor.Handlers(hub) {
		handlers[method] = o.guarded(handle)
	}
	return handlers
}

func (o *offer) guarded(handle nodelink.Handler) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
		if works, obstacle := o.state(); !works {
			return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s is not available on this computer: %s", o.executor.Capability(), brief(obstacle))
		}
		return handle(ctx, body, stream)
	}
}
