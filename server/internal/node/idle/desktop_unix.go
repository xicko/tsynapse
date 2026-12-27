//go:build !darwin && !windows

package idle

import (
	"context"
	"os"

	"github.com/godbus/dbus/v5"
)

func thisDesktop() desktop {
	return desktop{user: uint32(os.Getuid()), system: dialSystemBus, session: dialSessionBus}
}

func dialSystemBus(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSystemBus(dbus.WithContext(ctx))
}

func dialSessionBus(ctx context.Context) (*dbus.Conn, error) {
	connection, err := dbus.SessionBusPrivateNoAutoStartup(dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	if err := connection.Auth(nil); err != nil {
		_ = connection.Close()
		return nil, err
	}
	if err := connection.Hello(); err != nil {
		_ = connection.Close()
		return nil, err
	}
	return connection, nil
}

func look(ctx context.Context) (State, error) {
	return thisDesktop().look(ctx)
}

func follow(ctx context.Context, changed func()) error {
	return thisDesktop().follow(ctx, changed)
}
