package throttle

import "log/slog"

func waysOf(logger *slog.Logger) (first, spare way) {
	return newTurns(logger), nil
}
