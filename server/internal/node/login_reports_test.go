package node

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type loginHub struct {
	mutex   sync.Mutex
	failure error
	heard   []string
}

func (h *loginHub) Call(_ context.Context, method string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	told := parameters.(nodelink.Logins)
	if len(told.Logins) == 0 {
		h.heard = append(h.heard, strings.Join(append([]string{fmt.Sprintf("%s %+v", method, told.Sees)}, told.Keys...), " "))
	}
	for _, login := range told.Logins {
		h.heard = append(h.heard, method+" "+login.Address.String())
	}
	return h.failure
}

func (h *loginHub) turn(failure error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.failure = failure
}

func (h *loginHub) wants(t *testing.T, want ...string) {
	t.Helper()
	synctest.Wait()
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if !slices.Equal(h.heard, want) {
		t.Fatalf("the hub heard %q, want %q", h.heard, want)
	}
	h.heard = nil
}

type keptLogins struct {
	mutex   sync.Mutex
	waiting []nodelink.Login
	sees    nodelink.LoginSight
	keys    []string
	news    chan struct{}
}

func (k *keptLogins) News() <-chan struct{} { return k.news }

func (k *keptLogins) Waiting() nodelink.Logins {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return nodelink.Logins{Logins: slices.Clone(k.waiting), Sees: k.sees, Keys: k.keys}
}

func (k *keptLogins) Told(told nodelink.Logins) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.waiting = k.waiting[len(told.Logins):]
}

func (k *keptLogins) add(address string) {
	k.mutex.Lock()
	k.waiting = append(k.waiting, nodelink.Login{Service: nodelink.LoginSSH, Address: netip.MustParseAddr(address)})
	k.mutex.Unlock()
	k.news <- struct{}{}
}

func (h *loginHub) link(t *testing.T, kept *keptLogins) (*loginReports, chan error) {
	t.Helper()
	reports := &loginReports{hub: h, logins: kept, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler)}
	ended := make(chan error, 1)
	go func() { ended <- reports.keep(t.Context()) }()
	return reports, ended
}

func TestLoginsWaitForTheHub(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		kept, hub := &keptLogins{news: make(chan struct{}, 1)}, &loginHub{}
		reports, ended := hub.link(t, kept)
		kept.add("100.64.0.1")
		hub.wants(t)
		reports.begin()
		hub.wants(t, "node.logins 100.64.0.1")
		kept.add("100.64.0.2")
		hub.wants(t, "node.logins 100.64.0.2")

		hub.turn(errors.New("busy"))
		kept.add("100.64.0.3")
		hub.wants(t, "node.logins 100.64.0.3")
		hub.turn(nodelink.ErrDisconnected)
		until.StillAfter(tellLoginsAgain)
		if err := <-ended; !errors.Is(err, nodelink.ErrDisconnected) {
			t.Fatalf("the reports end with %v", err)
		}
		hub.wants(t, "node.logins 100.64.0.3")

		hub.turn(nil)
		reports, _ = hub.link(t, kept)
		reports.begin()
		hub.wants(t, "node.logins 100.64.0.3")
	})
}

func TestTheHubHearsWhenAComputerSeesNothingAnyMore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &loginHub{}
		reports, _ := hub.link(t, &keptLogins{news: make(chan struct{}, 1)})
		reports.begin()
		hub.wants(t, "node.logins {Logins:false FailedLogins:false}")
		until.StillAfter(time.Hour)
		hub.wants(t)
	})
}

func TestTheHubHearsOfANewKeyWithinTheHour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		kept, hub := &keptLogins{news: make(chan struct{}, 1)}, &loginHub{}
		reports, _ := hub.link(t, kept)
		reports.begin()
		hub.wants(t, "node.logins {Logins:false FailedLogins:false}")
		kept.mutex.Lock()
		kept.keys = []string{"SHA256:new"}
		kept.mutex.Unlock()
		until.StillAfter(lookForKeysAgain)
		hub.wants(t, "node.logins {Logins:false FailedLogins:false} SHA256:new")
	})
}

func TestTheHubHearsWhatAComputerCanSee(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		kept, hub := &keptLogins{news: make(chan struct{}, 1), sees: nodelink.LoginSight{Logins: true}}, &loginHub{}
		for range 2 {
			reports, ended := hub.link(t, kept)
			reports.begin()
			hub.wants(t, "node.logins {Logins:true FailedLogins:false}")
			hub.turn(nodelink.ErrDisconnected)
			kept.add("100.64.0.1")
			if err := <-ended; !errors.Is(err, nodelink.ErrDisconnected) {
				t.Errorf("the link ended with %v", err)
			}
			hub.wants(t, "node.logins 100.64.0.1")
			hub.turn(nil)
			kept.Told(kept.Waiting())
		}
	})
}

func TestAnOlderHubIsNotAskedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		kept := &keptLogins{news: make(chan struct{}, 1)}
		hub := &loginHub{failure: nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub")}
		reports, ended := hub.link(t, kept)
		reports.begin()
		kept.add("100.64.0.4")
		if err := <-ended; err != nil {
			t.Fatalf("an older hub ends the link: %v", err)
		}
		if waiting := kept.Waiting().Logins; len(waiting) != 1 {
			t.Fatalf("%d logins wait for a newer hub", len(waiting))
		}
	})
}
