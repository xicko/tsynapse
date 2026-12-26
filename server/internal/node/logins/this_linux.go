package logins

import (
	"context"

	"github.com/godbus/dbus/v5"
)

func thisComputer() source {
	return &logind{dial: func(ctx context.Context) (*dbus.Conn, error) { return dbus.ConnectSystemBus(dbus.WithContext(ctx)) }}
}
