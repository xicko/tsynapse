package news

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/idle"
)

const (
	lookForHands  = 30 * time.Second
	tellAgain     = time.Minute
	awayAfter     = 2 * time.Minute
	activityRoute = "/devices/%s/activity"
)

type activity struct {
	InUse bool `json:"inUse"`
}

type presence struct {
	idleTime func(ctx context.Context) (time.Duration, error)
	tell     func(ctx context.Context, inUse bool) error
	logger   *slog.Logger
}

func newPresence(hub *node.HubClient, logger *slog.Logger) *presence {
	var ownID string
	tell := func(ctx context.Context, inUse bool) error {
		if ownID == "" {
			var me sender
			if err := hub.Read(ctx, "/me", nil, &me); err != nil {
				return err
			}
			ownID = me.DeviceID
		}
		return hub.Put(ctx, fmt.Sprintf(activityRoute, ownID), activity{InUse: inUse})
	}
	return &presence{idleTime: idle.Time, tell: tell, logger: logger}
}

func (p *presence) run(ctx context.Context) error {
	ticker := time.NewTicker(lookForHands)
	defer ticker.Stop()
	var toldAt time.Time
	for {
		idleFor, err := p.idleTime(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			p.logger.Info("the phones ring although this computer is in use", "reason", err)
			return nil
		}
		inUse := idleFor < awayAfter
		isDue := time.Since(toldAt) >= tellAgain
		if inUse != !toldAt.IsZero() || inUse && isDue {
			switch err := p.tell(ctx, inUse); {
			case errors.Is(err, node.ErrUnknownPath):
				return nil
			case err != nil:
				p.logger.Debug("the hub does not know whether this computer is in use", "error", err)
			case inUse:
				toldAt = time.Now()
			default:
				toldAt = time.Time{}
			}
		}
		if err := wait(ctx, ticker.C); err != nil {
			return err
		}
	}
}
