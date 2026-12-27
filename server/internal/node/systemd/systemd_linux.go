package systemd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"
	bus "github.com/godbus/dbus/v5"
)

const patience = 10 * time.Second

type Work func(ctx context.Context, systemd *dbus.Conn) error

func OfUser(ctx context.Context, work Work) error {
	return with(ctx, "the systemd of this user", func(ctx context.Context) (*dbus.Conn, error) {
		return dbus.NewConnection(func() (*bus.Conn, error) { return connect(ctx) })
	}, work)
}

func OfSystem(ctx context.Context, work Work) error {
	return with(ctx, "the systemd of this computer", dbus.NewSystemConnectionContext, work)
}

func with(ctx context.Context, what string, open func(context.Context) (*dbus.Conn, error), work Work) error {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	systemd, err := open(ctx)
	if err != nil {
		return fmt.Errorf("reach %s: %w", what, err)
	}
	defer systemd.Close()
	return work(ctx, systemd)
}

func connect(ctx context.Context) (*bus.Conn, error) {
	address := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	if address == "" {
		address = fmt.Sprintf("unix:path=/run/user/%d/bus", os.Getuid())
	}
	return bus.Connect(address, bus.WithContext(ctx))
}
