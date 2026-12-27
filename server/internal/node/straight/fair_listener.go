package straight

import (
	"net"
	"net/netip"
	"sync"
)

type fairListener struct {
	net.Listener
	mostOfOne int

	mutex sync.Mutex
	open  map[netip.Addr]int
}

func newFairListener(listener net.Listener, mostOfOne int) *fairListener {
	return &fairListener{Listener: listener, mostOfOne: mostOfOne, open: map[netip.Addr]int{}}
}

func (l *fairListener) Accept() (net.Conn, error) {
	for {
		accepted, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		peer, err := netip.ParseAddrPort(accepted.RemoteAddr().String())
		if err != nil || !l.enter(peer.Addr()) {
			_ = accepted.Close()
			continue
		}
		return &countedConnection{Conn: accepted, leave: sync.OnceFunc(func() { l.leave(peer.Addr()) })}, nil
	}
}

func (l *fairListener) enter(peer netip.Addr) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.open[peer] >= l.mostOfOne {
		return false
	}
	l.open[peer]++
	return true
}

func (l *fairListener) leave(peer netip.Addr) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.open[peer]--
	if l.open[peer] == 0 {
		delete(l.open, peer)
	}
}

type countedConnection struct {
	net.Conn
	leave func()
}

func (c *countedConnection) Close() error {
	defer c.leave()
	return c.Conn.Close()
}
