package notifications

import (
	"github.com/xicko/tsynapse/server/internal/config"
)

const platform = "linux"

func findSource(config.Node) (source, error) {
	return bus{dial: dialSessionBus, apps: installedApps(), now: wallClock, patience: busTimeout}, nil
}
