//go:build unix

package folders

import (
	"context"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	liveProgram  = "TSYN_LIVE_SYNCTHING"
	liveOlder    = "TSYN_LIVE_SYNCTHING_OLDER"
	livePatience = 3 * time.Minute
)

type gate struct {
	listener net.Listener
	mutex    sync.Mutex
	to       string
	isOpen   bool
	links    map[net.Conn]bool
}

func newGate(t *testing.T) *gate {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	made := &gate{listener: listener, links: map[net.Conn]bool{}}
	t.Cleanup(func() { _ = listener.Close(); made.turn(false, "") })
	go func() {
		for {
			link, err := listener.Accept()
			if err != nil {
				return
			}
			go made.pass(link)
		}
	}()
	return made
}

func (g *gate) turn(isOpen bool, to string) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.isOpen, g.to = isOpen, to
	for link := range g.links {
		_ = link.Close()
	}
	clear(g.links)
}

func (g *gate) keep(link net.Conn) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.links[link] = true
}

func (g *gate) pass(link net.Conn) {
	g.keep(link)
	g.mutex.Lock()
	isOpen, to := g.isOpen, g.to
	g.mutex.Unlock()
	if !isOpen {
		return
	}
	beyond, err := (&net.Dialer{}).DialContext(context.Background(), "tcp", to)
	if err != nil {
		_ = link.Close()
		return
	}
	g.keep(beyond)
	go func() { _, _ = io.Copy(beyond, link); _ = beyond.Close() }()
	_, _ = io.Copy(link, beyond)
	_ = link.Close()
}

func newRealBench(t *testing.T, program string, onlyCallsOut bool) *bench {
	t.Helper()
	content, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	b := &bench{T: t}
	b.settleIn(pinned{version: "0.0.0", archive: "syncthing-linux-amd64-v0.0.0.tar.gz", programBytes: int64(len(content)), programSHA256: sum(content), onlyCallsOut: onlyCallsOut}, source{})
	if err := os.MkdirAll(b.keeper.base, privateFolder); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(b.keeper.base, b.keeper.pin.file()), content, 0o700); err != nil {
		t.Fatal(err)
	}
	b.start()
	return b
}

func (b *bench) files() map[string]string {
	b.Helper()
	root := filepath.Join(b.home, "Synced", "Personal")
	found := map[string]string{}
	entries, err := os.ReadDir(root)
	if err != nil {
		b.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil {
			b.Fatal(err)
		}
		found[entry.Name()] = string(content)
	}
	return found
}

type pair struct {
	*testing.T
	one, two *bench
}

func (p pair) states() (one, two nodelink.FolderState) {
	return p.one.onlyState(), p.two.onlyState()
}

func hasAll(own, other nodelink.FolderState) bool {
	return own.Phase == nodelink.FolderRests && own.Missing == 0 && own.Failed == 0 && own.Peers[0].Seen >= other.Sequence
}

func (p pair) isProven() bool {
	p.Helper()
	one, two := p.states()
	isLinked := one.Peers[0].IsLinked || two.Peers[0].IsLinked
	if !isLinked || !hasAll(one, two) || !hasAll(two, one) {
		return false
	}
	if first, second := p.one.files(), p.two.files(); !maps.Equal(first, second) {
		p.Fatalf("the numbers %+v and %+v prove that the folders are in sync, and they hold %d and %d files", one, two, len(first), len(second))
	}
	return true
}

func (p pair) until(what string, isSo func() bool) {
	p.Helper()
	began := time.Now()
	for time.Since(began) < livePatience {
		if isSo() {
			p.Logf("%s after %s", what, time.Since(began).Round(time.Second))
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	one, two := p.states()
	p.Fatalf("not reached: %s. The states are %+v and %+v", what, one, two)
}

func TestLiveTwoRealEnginesWithAFirewallBetweenThem(t *testing.T) {
	newest, older := os.Getenv(liveProgram), os.Getenv(liveOlder)
	if newest == "" {
		t.Skip("set " + liveProgram + " to the path of Syncthing")
	}
	programs := map[string]string{"both are new": newest}
	if older != "" {
		programs["one only calls out"] = older
	}
	for name, second := range programs {
		t.Run(name, func(t *testing.T) {
			p := pair{t, newRealBench(t, newest, false), newRealBench(t, second, second == older)}
			toOne, toTwo := newGate(t), newGate(t)
			p.one.write("Synced/Personal/one.txt", strings.Repeat("a", 5000))
			p.two.write("Synced/Personal/two.txt", "b")
			first := p.one.folder("Personal")
			first.MayHoldFiles = true
			for _, b := range []*bench{p.one, p.two} {
				b.want(first)
				p.until("an engine runs", func() bool { return b.keeper.shown() != nil })
				if err := b.keeper.shown().client.call(t.Context(), http.MethodPatch, "config/options", map[string]int{"reconnectionIntervalS": 5}, nil); err != nil {
					t.Fatal(err)
				}
			}
			reports := func(b *bench) nodelink.FoldersReport { report, _ := b.keeper.reported(); return report }
			meet := func(b *bench, other *bench, through *gate) {
				peer := nodelink.FolderPeer{Name: "other", EngineID: reports(other).EngineID}
				if reports(other).Port > 0 {
					peer.Address = through.listener.Addr().String()
				}
				wanted := first
				wanted.Peers = []nodelink.FolderPeer{peer}
				b.want(wanted)
			}
			meet(p.one, p.two, toTwo)
			meet(p.two, p.one, toOne)
			open := func() {
				toOne.turn(true, net.JoinHostPort("127.0.0.1", port(reports(p.one))))
				toTwo.turn(true, net.JoinHostPort("127.0.0.1", port(reports(p.two))))
			}
			shut := func() { toOne.turn(false, ""); toTwo.turn(false, "") }

			p.until("each knows the other", func() bool { one, two := p.states(); return len(one.Peers) == 1 && len(two.Peers) == 1 })
			p.until("the firewall is noticed", func() bool {
				if p.isProven() {
					t.Fatal("they are in sync through a closed gate")
				}
				_, two := p.states()
				return two.Peers[0].Obstacle == nodelink.FolderPeerSilent && two.Peers[0].LastSeen == nil
			})
			open()
			p.until("in sync after the gate opened", p.isProven)
			p.one.write("Synced/Personal/three.txt", strings.Repeat("c", 3_000_000))
			before, _ := p.states()
			p.until("the new file is noticed", func() bool { now, _ := p.states(); return now.Sequence > before.Sequence })
			p.until("in sync with the new file", p.isProven)
			shut()
			p.until("the link is gone", func() bool { one, two := p.states(); return !one.Peers[0].IsLinked && !two.Peers[0].IsLinked })
			p.two.write("Synced/Personal/four.txt", "d")
			_, before = p.states()
			p.until("the next file is noticed", func() bool { _, now := p.states(); return now.Sequence > before.Sequence })
			p.until("the firewall is noticed again", func() bool {
				if p.isProven() {
					t.Fatal("they are in sync through a closed gate")
				}
				_, two := p.states()
				return two.Peers[0].Obstacle == nodelink.FolderPeerSilent && two.Peers[0].LastSeen != nil
			})
			open()
			p.until("in sync at the end", p.isProven)
			if held := p.one.files(); len(held) != 4 {
				t.Fatalf("at the end there are %d files", len(held))
			}
		})
	}
}

func port(report nodelink.FoldersReport) string {
	if report.Port == 0 {
		return "1"
	}
	return strconv.Itoa(report.Port)
}
