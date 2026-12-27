package throttle

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	Paused    = 0
	Unlimited = 100

	Agents = "tsynapse-agents"
)

type seat interface {
	follow(tree *processes.Tree)
	hold()
	release()
	leave()
}

type way interface {
	isApproximate() bool
	enter(ctx context.Context, project, name string, process int) (seat, error)
	limit(ctx context.Context, percent int) error
}

type Throttle struct {
	logger *slog.Logger

	choose func() (first, spare way)

	mutex   sync.Mutex
	ways    []way
	isReady bool
	percent int
	problem error
	places  map[*Place]struct{}
}

type Place struct {
	throttle *Throttle
	seat     seat
}

func New(name string, logger *slog.Logger) *Throttle {
	return with(logger, func() (first, spare way) { return waysOf(name, logger) })
}

func with(logger *slog.Logger, choose func() (first, spare way)) *Throttle {
	return &Throttle{logger: logger, choose: choose, percent: Unlimited, places: map[*Place]struct{}{}}
}

func (t *Throttle) prepare(ctx context.Context) {
	if t.isReady {
		return
	}
	t.isReady = true
	first, spare := t.choose()
	for _, one := range []way{first, spare} {
		if one != nil {
			t.ways = append(t.ways, one)
		}
	}
	t.limit(ctx)
}

func (t *Throttle) limit(ctx context.Context) {
	if t.percent == Paused {
		return
	}
	var failures []error
	for _, one := range t.ways {
		failures = append(failures, one.limit(ctx, t.percent))
	}
	before := t.problem
	t.problem = errors.Join(failures...)
	switch {
	case t.problem == nil && before != nil:
		t.logger.Info("the system takes the limit of the agents again", "percent", t.percent)
	case t.problem != nil && (before == nil || before.Error() != t.problem.Error()):
		t.logger.Warn("what agents take is not limited", "percent", t.percent, "error", t.problem)
	}
}

func (t *Throttle) TryAgain(ctx context.Context) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.problem != nil {
		t.limit(ctx)
	}
}

func (t *Throttle) IsApproximate(ctx context.Context) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.prepare(ctx)
	return len(t.ways) > 0 && t.ways[0].isApproximate()
}

func (t *Throttle) Problem() error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.problem
}

func (t *Throttle) Set(ctx context.Context, percent int) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.prepare(ctx)
	wasPaused := t.percent == Paused
	t.percent = max(Paused, min(Unlimited, percent))
	t.limit(ctx)
	for place := range t.places {
		switch {
		case t.percent == Paused:
			place.seat.hold()
		case wasPaused:
			place.seat.release()
		}
	}
}

func (t *Throttle) Enter(ctx context.Context, project, name string, process int) *Place {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.prepare(ctx)
	for _, one := range t.ways {
		taken, err := one.enter(ctx, project, name, process)
		if err != nil {
			t.logger.Warn("an agent has no place under the limit", "session", name, "error", err)
			continue
		}
		place := &Place{throttle: t, seat: taken}
		t.places[place] = struct{}{}
		return place
	}
	return nil
}

func (p *Place) Follow(tree *processes.Tree) {
	if p == nil {
		return
	}
	p.throttle.mutex.Lock()
	defer p.throttle.mutex.Unlock()
	p.seat.follow(tree)
	if p.throttle.percent == Paused {
		p.seat.hold()
	}
}

func (p *Place) Leave() {
	if p == nil {
		return
	}
	p.throttle.mutex.Lock()
	defer p.throttle.mutex.Unlock()
	if _, isHere := p.throttle.places[p]; isHere {
		delete(p.throttle.places, p)
		p.seat.leave()
	}
}
