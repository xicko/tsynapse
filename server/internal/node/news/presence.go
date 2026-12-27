package news

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/idle"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	lookForHands  = 10 * time.Second
	lookAtTheLock = time.Minute
	lockSettles   = time.Second
	awayAfter     = 2 * time.Minute
	tellAgain     = awayAfter
	activityRoute = "/devices/%s/activity"

	lookAfterFailure = time.Minute
)

type activity struct {
	InUse bool `json:"inUse"`
}

type presence struct {
	look   func(ctx context.Context) (idle.State, error)
	follow func(ctx context.Context, changed func()) error
	tell   func(ctx context.Context, inUse bool) error
	logger *slog.Logger
}

func newPresence(hub *node.HubClient, logger *slog.Logger) *presence {
	ownID := whoAmI(hub)
	tell := func(ctx context.Context, inUse bool) error {
		id, err := ownID(ctx)
		if err != nil {
			return err
		}
		return hub.Put(ctx, fmt.Sprintf(activityRoute, id), activity{InUse: inUse})
	}
	return &presence{look: idle.Look, follow: idle.Follow, tell: tell, logger: logger}
}

func whoAmI(hub hub) func(ctx context.Context) (string, error) {
	var ownID string
	return func(ctx context.Context) (string, error) {
		if ownID != "" {
			return ownID, nil
		}
		var me sender
		if err := hub.Read(ctx, "/me", nil, &me); err != nil {
			return "", err
		}
		ownID = me.DeviceID
		return ownID, nil
	}
}

func (p *presence) run(ctx context.Context) error {
	var following sync.WaitGroup
	defer following.Wait()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	changed := make(chan struct{}, 1)
	following.Go(func() { p.followLock(ctx, changed) })
	var toldAt time.Time
	problem := ""
	for {
		seen, err := p.look(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if problem != err.Error() {
				problem = err.Error()
				p.logger.Info("the hub does not hear for now whether this computer is in use", "reason", err)
			}
			if err := waitForChange(ctx, changed, lookAfterFailure); err != nil {
				return err
			}
			continue
		}
		problem = ""
		inUse := !seen.IsAway && seen.Unused < awayAfter
		if inUse != !toldAt.IsZero() || inUse && clock.Since(toldAt) >= tellAgain {
			switch err := p.tell(ctx, inUse); {
			case errors.Is(err, node.ErrUnknownPath):
				return nil
			case err != nil:
				p.logger.Debug("the hub does not know whether this computer is in use", "error", err)
			case inUse:
				toldAt = clock.Now()
			default:
				toldAt = time.Time{}
			}
		}
		if err := waitForChange(ctx, changed, untilNextLook(seen, inUse, toldAt)); err != nil {
			return err
		}
	}
}

func (p *presence) followLock(ctx context.Context, changed chan<- struct{}) {
	err := p.follow(ctx, func() {
		poke.Send(changed)
	})
	if err != nil && ctx.Err() == nil {
		p.logger.Info("a lock of the screen is noticed later", "reason", err)
	}
}

func untilNextLook(seen idle.State, inUse bool, toldAt time.Time) time.Duration {
	switch isTold := !toldAt.IsZero(); {
	case inUse != isTold:
		return lookForHands
	case inUse:
		return max(time.Second, min(awayAfter-seen.Unused, tellAgain-clock.Since(toldAt)))
	case seen.IsAway:
		return lookAtTheLock
	default:
		return lookForHands
	}
}

func waitForChange(ctx context.Context, changed <-chan struct{}, atMost time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-changed:
		return wait(ctx, time.After(lockSettles))
	case <-time.After(atMost):
		return nil
	}
}
