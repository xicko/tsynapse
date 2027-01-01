//go:build !darwin && !windows

package idle

import (
	"context"
	"os"

	"github.com/godbus/dbus/v5"
)

func thisDesktop() desktop {
	return desktop{user: int64(os.Getuid()), system: dialSystemBus, session: SessionBus}
}

func dialSystemBus(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSystemBus(dbus.WithContext(ctx))
}

func SessionBus(ctx context.Context) (*dbus.Conn, error) {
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
	return thisDesktop().follow(ctx, func() {}, changed)
}

func FollowFront(ctx context.Context, changed func()) error {
	return thisDesktop().follow(ctx, changed, changed)
}

func InFront(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	return thisDesktop().inFront(ctx)
}
