package power

import (
	"context"
	"os"

	"github.com/godbus/dbus/v5"
)

func thisComputer() computer {
	return linux{manager: loginBus{user: uint32(os.Getuid()), dial: dialSystemBus, dialDesktop: dialSessionBus}}
}

func dialSystemBus(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSystemBus(dbus.WithContext(ctx))
}

func dialSessionBus(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSessionBus(dbus.WithContext(ctx))
}
