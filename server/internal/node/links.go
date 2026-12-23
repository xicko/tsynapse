package node

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	firstDelay   = time.Second
	longestDelay = time.Minute
	stableAfter  = time.Minute
	chanceShare  = 5

	lookInterval    = 5 * time.Second
	standingTimeout = 2 * time.Second
	awayStanding    = "away"

	longestReason = 300
)

type Network interface {
	Standing(ctx context.Context) (string, error)
}

type keeper struct {
	network Network
	logger  *slog.Logger
	clock   func() time.Time
}

func KeepLinked(ctx context.Context, network Network, logger *slog.Logger, connect func(ctx context.Context) error) {
	keeper{network: network, logger: logger, clock: time.Now}.keep(ctx, connect)
}

func (k keeper) keep(ctx context.Context, connect func(ctx context.Context) error) {
	delay := firstDelay
	for ctx.Err() == nil {
		started := time.Now()
		reason := connect(ctx)
		if time.Since(started) > stableAfter {
			delay = firstDelay
		}
		if ctx.Err() != nil {
			return
		}
		k.logger.Warn("the hub link is down", "retry", delay, "reason", brief(reason))
		if k.pause(ctx, delay+chance(delay/chanceShare)) {
			delay = firstDelay
			continue
		}
		delay = min(delay*2, longestDelay)
	}
}

func (k keeper) pause(ctx context.Context, delay time.Duration) (isWorthATry bool) {
	naps := nodelink.WatchNaps(k.clock)
	before := k.standing(ctx, delay)
	for delay > 0 && ctx.Err() == nil {
		step := min(delay, lookInterval)
		select {
		case <-ctx.Done():
			return false
		case <-time.After(step):
		}
		delay -= step
		if naps.After(step) > 0 {
			return true
		}
		now := k.standing(ctx, delay)
		if now == "" {
			continue
		}
		if before != "" && now != before && now != awayStanding {
			return true
		}
		before = now
	}
	return false
}

func (k keeper) standing(ctx context.Context, delay time.Duration) string {
	if delay < lookInterval {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, standingTimeout)
	defer cancel()
	standing, err := k.network.Standing(ctx)
	if err != nil {
		return awayStanding
	}
	return standing
}

func chance(most time.Duration) time.Duration {
	drawn, err := rand.Int(rand.Reader, big.NewInt(int64(most)+1))
	if err != nil {
		return 0
	}
	return time.Duration(drawn.Int64())
}

func ReportLinked(logger *slog.Logger, device string, capabilities []nodelink.Capability) {
	logger.Info("linked to the hub", "device", device, "capabilities", capabilities)
}

func brief(reason error) string {
	text := []rune(fmt.Sprint(reason))
	if len(text) <= longestReason {
		return string(text)
	}
	return string(text[:longestReason-1]) + "…"
}
