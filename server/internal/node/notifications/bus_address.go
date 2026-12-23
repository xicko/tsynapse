package notifications

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/godbus/dbus/v5"
)

var errNoSocket = errors.New("the address of the session bus names no Unix socket")

func dialSessionBus(ctx context.Context) (net.Conn, error) {
	return dialBus(ctx, sessionBusAddress())
}

func sessionBusAddress() string {
	if address := os.Getenv("DBUS_SESSION_BUS_ADDRESS"); address != "" && address != "autolaunch:" {
		return address
	}
	folder := os.Getenv("XDG_RUNTIME_DIR")
	if folder == "" {
		folder = fmt.Sprintf("/run/user/%d", os.Geteuid())
	}
	return "unix:path=" + dbus.EscapeBusAddressValue(filepath.Join(folder, "bus"))
}

func dialBus(ctx context.Context, address string) (net.Conn, error) {
	failure := errNoSocket
	for place := range strings.SplitSeq(address, ";") {
		name := socketName(place)
		if name == "" {
			continue
		}
		socket, err := (&net.Dialer{}).DialContext(ctx, "unix", name)
		if err == nil {
			return socket, nil
		}
		failure = err
	}
	return nil, failure
}

func socketName(place string) string {
	settings, isUnix := strings.CutPrefix(place, "unix:")
	if !isUnix {
		return ""
	}
	for setting := range strings.SplitSeq(settings, ",") {
		key, escaped, _ := strings.Cut(setting, "=")
		value, err := dbus.UnescapeBusAddressValue(escaped)
		if err != nil {
			return ""
		}
		switch key {
		case "path":
			return value
		case "abstract":
			return "@" + value
		}
	}
	return ""
}
