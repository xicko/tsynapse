package straight

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

type fakeListener struct {
	net.Listener
	accepted chan net.Conn
}

func (l fakeListener) Accept() (net.Conn, error) {
	accepted, open := <-l.accepted
	if !open {
		return nil, net.ErrClosed
	}
	return accepted, nil
}

type fakeConnection struct {
	net.Conn
	peer   netip.Addr
	closed chan struct{}
}

func (c fakeConnection) RemoteAddr() net.Addr {
	return net.TCPAddrFromAddrPort(netip.AddrPortFrom(c.peer, 4000))
}

func (c fakeConnection) Close() error {
	close(c.closed)
	return nil
}

func TestOneDeviceCannotTakeEveryConnection(t *testing.T) {
	t.Parallel()
	listener := fakeListener{accepted: make(chan net.Conn, 8)}
	fair := newFairListener(listener, 2)
	greedy, other := netip.MustParseAddr("100.64.0.7"), netip.MustParseAddr("100.64.0.8")
	connect := func(peer netip.Addr) fakeConnection {
		connection := fakeConnection{peer: peer, closed: make(chan struct{})}
		listener.accepted <- connection
		return connection
	}
	accept := func(want netip.Addr) net.Conn {
		t.Helper()
		accepted, err := fair.Accept()
		if err != nil {
			t.Fatal(err)
		}
		if got := netip.MustParseAddrPort(accepted.RemoteAddr().String()).Addr(); got != want {
			t.Fatalf("%s got in, want %s", got, want)
		}
		return accepted
	}
	connect(greedy)
	connect(greedy)
	third := connect(greedy)
	connect(other)
	first := accept(greedy)
	accept(greedy)
	accept(other)
	until.Received(t, third.closed)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	connect(greedy)
	accept(greedy)
	close(listener.accepted)
	if _, err := fair.Accept(); err == nil {
		t.Fatal("a closed listener still accepts")
	}
}
