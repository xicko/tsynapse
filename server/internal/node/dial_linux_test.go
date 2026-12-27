package node

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheLinkKeepsLittleUnsentOnBothSides(t *testing.T) {
	t.Parallel()
	hubSide, accepted := make(chan net.Conn, 1), make(chan struct{})
	hub := httptest.NewUnstartedServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		defer close(accepted)
		if _, err := nodelink.Accept(response, request); err != nil {
			t.Error(err)
		}
	}))
	hub.Config.ConnContext = func(ctx context.Context, connection net.Conn) context.Context {
		hubSide <- connection
		return ctx
	}
	hub.Start()
	defer hub.Close()
	var nodeSide net.Conn
	open := func(ctx context.Context, network, address string) (net.Conn, error) {
		connection, err := (&net.Dialer{}).DialContext(ctx, network, address)
		nodeSide = connection
		return connection, err
	}
	connection, _, err := dialer{address: hub.URL, tailnet: fakeTailnet{}, open: open}.dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.CloseNow() }()
	<-accepted
	for side, wire := range map[string]net.Conn{"node": nodeSide, "hub": <-hubSide} {
		if most := unsentLimit(t, wire); most < 1 || most > 1<<20 {
			t.Errorf("the side of the %s may hold %d bytes unsent", side, most)
		}
	}
}

func unsentLimit(t *testing.T, connection net.Conn) (most int) {
	t.Helper()
	raw, err := connection.(*net.TCPConn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var problem error
	err = raw.Control(func(socket uintptr) {
		most, problem = unix.GetsockoptInt(int(socket), unix.IPPROTO_TCP, unix.TCP_NOTSENT_LOWAT)
	})
	if err != nil || problem != nil {
		t.Fatal(err, problem)
	}
	return most
}
