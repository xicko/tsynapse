package awake

import (
	"context"
	"log/slog"
	"time"
)

const (
	lookInterval  = 15 * time.Second
	powerInterval = time.Minute
	powerTimeout  = 5 * time.Second
	lingering     = time.Minute
	leastLevel    = 20
)

type Work interface {
	Busy() string
}

type Power func(ctx context.Context) (level int, onBattery bool, err error)

type Hold interface {
	Ended() bool
	Release()
}

type Keeper struct {
	work   []Work
	power  Power
	take   func() (Hold, error)
	logger *slog.Logger

	hold       Hold
	reason     string
	busyUntil  time.Time
	powerUntil time.Time
	enough     bool
	problem    string
}

func New(work []Work, power Power, logger *slog.Logger) *Keeper {
	return &Keeper{work: work, power: power, take: take, logger: logger}
}

func (k *Keeper) Run(ctx context.Context) {
	defer k.release()
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	for {
		k.look(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (k *Keeper) look(ctx context.Context) {
	now := time.Now()
	if reason := k.busy(); reason != "" {
		k.reason, k.busyUntil = reason, now.Add(lingering)
	}
	if !now.Before(k.busyUntil) || !k.hasPower(ctx, now) {
		k.release()
		return
	}
	if k.hold != nil && !k.hold.Ended() {
		return
	}
	k.hold = nil
	hold, err := k.take()
	if err != nil {
		k.complain(err)
		return
	}
	k.hold, k.problem = hold, ""
	k.logger.Info("this computer is kept awake", "reason", k.reason)
}

func (k *Keeper) busy() string {
	for _, work := range k.work {
		if reason := work.Busy(); reason != "" {
			return reason
		}
	}
	return ""
}

func (k *Keeper) hasPower(ctx context.Context, now time.Time) bool {
	if now.Before(k.powerUntil) {
		return k.enough
	}
	ctx, cancel := context.WithTimeout(ctx, powerTimeout)
	defer cancel()
	level, onBattery, err := k.power(ctx)
	k.powerUntil = now.Add(powerInterval)
	k.enough = err == nil && (!onBattery || level > leastLevel)
	return k.enough
}

func (k *Keeper) release() {
	if k.hold == nil {
		return
	}
	k.hold.Release()
	k.hold = nil
	k.logger.Info("this computer may sleep again")
}

func (k *Keeper) complain(err error) {
	if err.Error() != k.problem {
		k.logger.Warn("this computer may fall asleep while it works", "error", err)
	}
	k.problem = err.Error()
}
