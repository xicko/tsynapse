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
	chosen sync.Once
	first  way
	spare  way

	mutex   sync.Mutex
	percent int
	problem error
	places  map[*Place]struct{}
}

type Place struct {
	throttle *Throttle
	seat     seat
}

func New(logger *slog.Logger) *Throttle {
	return with(logger, func() (first, spare way) { return waysOf(logger) })
}

func with(logger *slog.Logger, choose func() (first, spare way)) *Throttle {
	return &Throttle{logger: logger, choose: choose, percent: Unlimited, places: map[*Place]struct{}{}}
}

func (t *Throttle) ways() []way {
	t.chosen.Do(func() { t.first, t.spare = t.choose() })
	var known []way
	for _, one := range []way{t.first, t.spare} {
		if one != nil {
			known = append(known, one)
		}
	}
	return known
}

func (t *Throttle) IsApproximate() bool {
	ways := t.ways()
	return len(ways) > 0 && ways[0].isApproximate()
}

func (t *Throttle) Problem() error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.problem
}

func (t *Throttle) Set(ctx context.Context, percent int) {
	percent = max(Paused, min(Unlimited, percent))
	ways := t.ways()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	before := t.percent
	t.percent = percent
	if percent == Paused {
		for place := range t.places {
			place.seat.hold()
		}
		return
	}
	var failures []error
	for _, one := range ways {
		failures = append(failures, one.limit(ctx, percent))
	}
	t.problem = errors.Join(failures...)
	if t.problem != nil {
		t.logger.Warn("what agents take is not limited", "percent", percent, "error", t.problem)
	}
	if before == Paused {
		for place := range t.places {
			place.seat.release()
		}
	}
}

func (t *Throttle) Enter(ctx context.Context, project, name string, process int) *Place {
	ways := t.ways()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	for _, one := range ways {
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
