package serverstest

import (
	"net"
	"strconv"
	"sync"
	"testing"
)

type Gate struct {
	Port int

	mutex    sync.Mutex
	open     map[net.Conn]struct{}
	left     int64
	cuts     bool
	isShut   bool
	passed   int64
	refused  int
	listener net.Listener
}

func InFrontOf(t *testing.T, host string, port int) *Gate {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, isTCP := listener.Addr().(*net.TCPAddr)
	if !isTCP {
		t.Fatal("the gate has no port")
	}
	made := &Gate{Port: address.Port, open: map[net.Conn]struct{}{}, listener: listener}
	t.Cleanup(func() {
		_ = listener.Close()
		made.shut()
	})
	go made.serve(net.JoinHostPort(host, strconv.Itoa(port)))
	return made
}

func (g *Gate) CutAfter(bytes int64) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.cuts, g.left = true, bytes
}

func (g *Gate) Open() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.isShut, g.passed = false, 0
}

func (g *Gate) Passed() int64 {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.passed
}

func (g *Gate) Refused() int {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.refused
}

func (g *Gate) serve(address string) {
	for {
		near, err := g.listener.Accept()
		if err != nil {
			return
		}
		far, err := net.Dial("tcp", address)
		if err != nil || !g.keep(near, far) {
			_ = near.Close()
			if far != nil {
				_ = far.Close()
			}
			continue
		}
		go g.carry(near, far)
		go g.carry(far, near)
	}
}

func (g *Gate) keep(both ...net.Conn) bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if g.isShut {
		g.refused++
		return false
	}
	for _, one := range both {
		g.open[one] = struct{}{}
	}
	return true
}

func (g *Gate) carry(from, to net.Conn) {
	defer func() {
		_, _ = from.Close(), to.Close()
	}()
	buffer := make([]byte, 16<<10)
	for {
		count, err := from.Read(buffer)
		if count > 0 {
			if g.isCutBy(int64(count)) {
				g.shut()
				return
			}
			if _, err := to.Write(buffer[:count]); err != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func (g *Gate) isCutBy(count int64) bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.passed += count
	if !g.cuts {
		return g.isShut
	}
	g.left -= count
	if g.left > 0 {
		return false
	}
	g.cuts, g.isShut = false, true
	return true
}

func (g *Gate) shut() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	for one := range g.open {
		_ = one.Close()
	}
	clear(g.open)
}
