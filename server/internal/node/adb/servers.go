package adb

import (
	"context"
	"net/netip"
	"os"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var noConnectionByItself = []string{"ADB_MDNS_AUTO_CONNECT=0"}

func isAddress(serial string) bool {
	address, err := netip.ParseAddrPort(serial)
	return err == nil && address.Port() != 0
}

func isForAddress(arguments []string) bool {
	return len(arguments) > 1 && isAddress(arguments[1])
}

func (e *Executor) environmentFor(ctx context.Context, overNetwork bool) (environment []string, release func(), err error) {
	environment = slices.Concat(noConnectionByItself, os.Environ(), e.environment)
	if !overNetwork || e.isSimulated {
		return environment, func() {}, nil
	}
	server, release, err := e.network.Hold(ctx)
	if err != nil {
		if nodelink.IsADBTooOld(err) {
			return nil, nil, err
		}
		return nil, nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s", err)
	}
	return slices.Concat(environment, server.Environment()), release, nil
}
