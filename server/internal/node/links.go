package node

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	firstDelay   = time.Second
	longestDelay = time.Minute
	stableAfter  = time.Minute

	longestReason = 300
)

func KeepLinked(ctx context.Context, logger *slog.Logger, connect func(ctx context.Context) error) {
	delay := firstDelay
	for ctx.Err() == nil {
		started := time.Now()
		reason := connect(ctx)
		if time.Since(started) > stableAfter {
			delay = firstDelay
		}
		pause(ctx, logger, delay, reason)
		delay = min(delay*2, longestDelay)
	}
}

func ReportLinked(logger *slog.Logger, device string, capabilities []nodelink.Capability) {
	logger.Info("linked to the hub", "device", device, "capabilities", capabilities)
}

func pause(ctx context.Context, logger *slog.Logger, delay time.Duration, reason error) {
	if ctx.Err() != nil {
		return
	}
	logger.Warn("the hub link is down", "retry", delay, "reason", brief(reason))
	select {
	case <-ctx.Done():
	case <-time.After(delay):
	}
}

func brief(reason error) string {
	text := []rune(fmt.Sprint(reason))
	if len(text) <= longestReason {
		return string(text)
	}
	return string(text[:longestReason-1]) + "…"
}
