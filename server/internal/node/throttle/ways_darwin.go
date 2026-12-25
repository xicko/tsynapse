package throttle

import "log/slog"

func waysOf(_ string, logger *slog.Logger) (first, spare way) {
	return newTurns(logger), nil
}
