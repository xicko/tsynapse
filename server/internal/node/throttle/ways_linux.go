package throttle

import (
	"context"
	"log/slog"
	"time"
)

const openPatience = 10 * time.Second

func waysOf(name string, logger *slog.Logger) (first, spare way) {
	ctx, cancel := context.WithTimeout(context.Background(), openPatience)
	defer cancel()
	slices, err := openSlices(ctx, name, logger)
	if err != nil {
		logger.Info("agents are limited in short turns, because systemd does not do it here", "reason", err)
		return newTurns(logger), nil
	}
	return slices, newTurns(logger)
}
