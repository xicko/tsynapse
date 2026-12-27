package comeback

import (
	"context"
	"fmt"
	"os"

	"github.com/coreos/go-systemd/v22/dbus"

	"github.com/xicko/tsynapse/server/internal/node/systemd"
)

const (
	replacing = "replace"
	done      = "done"
)

func mayStart(one Thing) bool { return !one.OfSystem || os.Geteuid() == 0 }

func startService(ctx context.Context, one Thing) error {
	start := func(ctx context.Context, conn *dbus.Conn) error {
		ended := make(chan string, 1)
		if _, err := conn.StartUnitContext(ctx, one.Name+serviceEnding, replacing, ended); err != nil {
			return fmt.Errorf("start a service: %w", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case result := <-ended:
			if result != done {
				return fmt.Errorf("start a service: it is %s", result)
			}
			return nil
		}
	}
	if one.OfSystem {
		return systemd.OfSystem(ctx, start)
	}
	return systemd.OfUser(ctx, start)
}
