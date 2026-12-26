package notifications

import (
	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	OnlyTheAppReads = false

	platform = "linux"
)

func findSource(config.Node) (source, error) {
	return bus{dial: dialSessionBus, apps: installedApps(), now: clock.Now, patience: busTimeout}, nil
}
