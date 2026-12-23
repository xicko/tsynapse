package notifications

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	firstDelay     = time.Second
	longestDelay   = time.Minute
	stableAfter    = time.Minute
	expireInterval = time.Minute
)

type source interface {
	watch(ctx context.Context, ready func(), post func(posted)) error
}

type Executor struct {
	source   source
	missing  error
	platform string
	outbox   *outbox
	recent   *recent
	turns    *rate.Limiter
	logger   *slog.Logger
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	found, err := findSource(settings)
	return newExecutor(found, err, logger)
}

func newExecutor(found source, missing error, logger *slog.Logger) *Executor {
	return &Executor{
		source:   found,
		missing:  missing,
		platform: platform,
		outbox:   newOutbox(wallClock),
		recent:   newRecent(wallClock),
		turns:    rate.NewLimiter(rate.Every(betweenTurns), mostAtOnce),
		logger:   logger,
	}
}

func wallClock() time.Time {
	return time.Now().Round(0)
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityNotifications
}

func (e *Executor) Available(context.Context) error {
	return e.missing
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return nil
}

func (e *Executor) Watch(ctx context.Context) {
	var expiring sync.WaitGroup
	defer expiring.Wait()
	expiring.Go(func() { e.expireOften(ctx) })

	state := &sourceState{capability: e.Capability(), logger: e.logger}
	delay := firstDelay
	for ctx.Err() == nil {
		started := time.Now()
		reason := e.source.watch(ctx, state.works, e.accept)
		if ctx.Err() != nil {
			return
		}
		state.failed(reason)
		if time.Since(started) > stableAfter {
			delay = firstDelay
		}
		pause(ctx, delay)
		delay = min(delay*2, longestDelay)
	}
}

func (e *Executor) expireOften(ctx context.Context) {
	for ctx.Err() == nil {
		e.outbox.expire()
		pause(ctx, expireInterval)
	}
}

func (e *Executor) accept(post posted) {
	post = post.trimmed()
	if post.isEmpty() || post.isOwn() || post.isBrowserDownload() || e.recent.saysNothingNew(post) {
		return
	}
	e.outbox.add(post.content(e.platform))
}

func pause(ctx context.Context, delay time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(delay):
	}
}

type sourceState struct {
	capability nodelink.Capability
	logger     *slog.Logger
	problem    string
}

func (s *sourceState) works() {
	if s.problem != "" {
		s.logger.Info("a capability is on again", "capability", s.capability)
	}
	s.problem = ""
}

func (s *sourceState) failed(reason error) {
	if problem := reason.Error(); problem != s.problem {
		s.logger.Warn("a capability is off", "capability", s.capability, "reason", reason)
		s.problem = problem
	}
}
