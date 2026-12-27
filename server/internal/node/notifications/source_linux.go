package notifications

import (
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	OnlyTheAppReads = false

	platform = "linux"
)

func findSource(config.Node, *slog.Logger) (source, error) {
	return bus{dial: dialSessionBus, apps: installedApps(), now: clock.Now, patience: busTimeout}, nil
}
