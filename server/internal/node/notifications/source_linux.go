package notifications

import (
	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/config"
)

const platform = "linux"

func findSource(config.Node) (source, error) {
	return bus{dial: dbus.SessionBusPrivateNoAutoStartup, apps: installedApps(), now: wallClock, patience: busTimeout}, nil
}
