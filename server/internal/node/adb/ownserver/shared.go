package ownserver

import (
	"cmp"
	"context"
	"net"
	"os"
	"strings"
)

type Shared struct{}

func (Shared) Dial(ctx context.Context) (net.Conn, error) {
	network, address := sharedSocket(os.Getenv)
	return (&net.Dialer{}).DialContext(ctx, network, address)
}

func sharedSocket(setting func(string) string) (network, address string) {
	named := setting("ADB_SERVER_SOCKET")
	if path, isFile := strings.CutPrefix(named, "localfilesystem:"); isFile {
		return socketFile, path
	}
	host := cmp.Or(setting("ANDROID_ADB_SERVER_ADDRESS"), "127.0.0.1")
	port := cmp.Or(setting("ANDROID_ADB_SERVER_PORT"), "5037")
	if place, isTCP := strings.CutPrefix(named, "tcp:"); isTCP {
		port = place
		if namedHost, namedPort, err := net.SplitHostPort(place); err == nil {
			host, port = cmp.Or(namedHost, "127.0.0.1"), namedPort
		}
	}
	return "tcp", net.JoinHostPort(host, port)
}
