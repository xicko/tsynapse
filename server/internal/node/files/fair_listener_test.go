package files

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/netip"
	"testing"
	"time"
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
	<-third.closed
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

func TestAStrangerCannotHoldAConnection(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.body = 50 * time.Millisecond
	sent := h.introduce(described("a.txt", pattern(10, 1)))
	host := netip.AddrPortFrom(here, sent.Port).String()
	for request, want := range map[string]int{
		"OPTIONS /api/v1/uploads/x": http.StatusNoContent,
		"POST /nothing":             http.StatusNotFound,
		"POST /api/v1/uploads/x":    http.StatusMethodNotAllowed,
	} {
		connection, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", host)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(connection, request+" HTTP/1.1\r\nHost: "+host+"\r\nContent-Length: 1\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		if err := connection.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		reader := bufio.NewReader(connection)
		response, err := http.ReadResponse(reader, nil)
		if err != nil || response.StatusCode != want {
			t.Fatalf("%s got %v, %v, want %d", request, response, err, want)
		}
		_ = response.Body.Close()
		if _, err := io.Copy(io.Discard, reader); err != nil {
			t.Fatalf("%s keeps its connection: %v", request, err)
		}
		_ = connection.Close()
	}
}
