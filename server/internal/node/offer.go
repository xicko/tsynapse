package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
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

type adaptable interface {
	Adapt(settings config.Node)
}

type stoppable interface {
	TurnOff()
}

type busy interface {
	Busy() string
}

type holding interface {
	Holds() string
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
	isNew    bool

	life  context.Context
	end   context.CancelCauseFunc
	first *check

	mutex    sync.Mutex
	ended    bool
	group    sync.WaitGroup
	works    bool
	obstacle error
	failures int
	current  *check

	prepared chan struct{}
	hurry    chan struct{}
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

func newOffer(ctx context.Context, executor Executor, logger *slog.Logger, changed func()) *offer {
	life, end := context.WithCancelCause(ctx)
	return &offer{executor: executor, logger: logger, changed: changed, life: life, end: end, prepared: make(chan struct{}), hurry: make(chan struct{}, 1)}
}

func (o *offer) capability() nodelink.Capability {
	return o.executor.Capability()
}

func (o *offer) do(work func()) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.ended {
		return false
	}
	o.group.Go(work)
	return true
}

func (o *offer) checkSoon() {
	poke.Send(o.hurry)
}

func (o *offer) begin() {
	go o.follow(o.first)
	o.do(o.watch)
}

func (o *offer) retire(reason error) {
	if o.isPrepared() {
		if working, stops := o.executor.(stoppable); stops {
			working.TurnOff()
		}
	}
	o.mutex.Lock()
	o.ended = true
	o.mutex.Unlock()
	o.end(reason)
	o.group.Wait()
	o.close()
}

func (o *offer) check() *check {
	ctx := o.life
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
	if o.obstacle != nil || o.isNew {
		o.logger.Info("a capability is on again", "capability", o.capability())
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
	o.logger.Warn("a capability is off", "capability", o.capability(), "reason", shorten.To(logfile.Say(reason), longestReason))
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

func (o *offer) follow(running *check) {
	delay := firstRecheck
	for {
		select {
		case <-o.life.Done():
			return
		case <-running.finished:
		}
		if running.final {
			return
		}
		select {
		case <-o.life.Done():
			return
		case <-o.hurry:
			delay = 0
		case <-time.After(delay):
		}
		delay = min(max(delay*2, firstRecheck), checkInterval)
		running = o.check()
	}
}

func (o *offer) watch() {
	running, watches := o.executor.(watcher)
	if !watches {
		return
	}
	select {
	case <-o.life.Done():
	case <-o.prepared:
		running.Watch(o.life)
	}
}

func (o *offer) close() {
	if running, holds := o.executor.(closer); holds && o.isPrepared() {
		running.Close()
	}
}

func (o *offer) serve(ctx context.Context, hub Caller, method string, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	if works, obstacle := o.state(); !works {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s is not available on this computer: %s", o.capability(), brief(obstacle))
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	defer context.AfterFunc(o.life, func() { stop(context.Cause(o.life)) })()
	return o.executor.Handlers(hub)[method](ctx, body, stream)
}
