package notifications

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/clock"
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
	source    source
	missing   error
	platform  string
	folder    func() (string, error)
	outbox    *outbox
	recent    *recent
	batchSize *batchSize
	batched   *rate.Limiter
	turns     *rate.Limiter
	health    *health
	logger    *slog.Logger
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	found, err := findSource(settings, logger)
	made := newExecutor(found, err, logger)
	made.folder = spoolFolder(settings)
	return made
}

func newExecutor(found source, missing error, logger *slog.Logger) *Executor {
	return &Executor{
		source:    found,
		missing:   missing,
		platform:  platform,
		outbox:    newOutbox(clock.Now, logger),
		recent:    newRecent(clock.Now),
		batchSize: newBatchSize(),
		batched:   rate.NewLimiter(rate.Every(betweenBatched), mostBatchedAtOnce),
		turns:     rate.NewLimiter(rate.Every(betweenTurns), mostAtOnce),
		health:    newHealth(clock.Now),
		logger:    logger,
	}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityNotifications
}

func (e *Executor) Available(context.Context) error {
	folder, err := e.folder()
	if err != nil {
		e.logger.Warn("notifications that wait for the hub are only in memory", "error", err)
		return node.Final(e.missing)
	}
	if e.missing != nil {
		e.reportLeft((&spool{folder: folder}).removeIfOld(clock.Now()))
		return node.Final(e.missing)
	}
	e.outbox.keepIn(folder)
	return nil
}

func (e *Executor) SwitchedOff() {
	folder, err := e.folder()
	if err == nil {
		err = errors.Join((&spool{folder: folder}).remove(), forgetHandled(folder))
	}
	e.reportLeft(err)
}

func (e *Executor) reportLeft(err error) {
	if err != nil {
		e.logger.Warn("notifications of this computer stay on its disk", "error", err)
	}
}

func (e *Executor) Close() {
	e.outbox.close()
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return nil
}

func (e *Executor) Watch(ctx context.Context) {
	var keeping sync.WaitGroup
	defer keeping.Wait()
	keeping.Go(func() { e.expireOften(ctx) })
	keeping.Go(func() { e.outbox.keepSaving(ctx) })

	state := &sourceState{capability: e.Capability(), logger: e.logger}
	works := func() {
		state.works()
		e.health.works()
	}
	delay := firstDelay
	for ctx.Err() == nil {
		started := time.Now()
		reason := e.source.watch(ctx, works, e.accept)
		if ctx.Err() != nil {
			return
		}
		state.failed(reason)
		e.health.failed()
		if clock.AwakeSince(started) > stableAfter {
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
