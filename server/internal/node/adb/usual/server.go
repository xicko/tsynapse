package usual

import (
	"cmp"
	"context"
	"net"
	"os"
	"strings"
)

const socketFile = "unix"

type Server struct {
	network string
	address string
}

func Find() Server { return findWith(os.Getenv) }

func (s Server) Dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, s.network, s.address)
}

func (s Server) isThere(ctx context.Context) bool {
	connection, err := s.Dial(ctx)
	if err == nil {
		_ = connection.Close()
	}
	return err == nil
}

func findWith(setting func(string) string) Server {
	named := setting("ADB_SERVER_SOCKET")
	if path, isFile := strings.CutPrefix(named, "localfilesystem:"); isFile {
		return Server{network: socketFile, address: path}
	}
	host := cmp.Or(setting("ANDROID_ADB_SERVER_ADDRESS"), "127.0.0.1")
	port := cmp.Or(setting("ANDROID_ADB_SERVER_PORT"), "5037")
	if place, isTCP := strings.CutPrefix(named, "tcp:"); isTCP {
		port = place
		if namedHost, namedPort, err := net.SplitHostPort(place); err == nil {
			host, port = cmp.Or(namedHost, "127.0.0.1"), namedPort
		}
	}
	return Server{network: "tcp", address: net.JoinHostPort(host, port)}
}
