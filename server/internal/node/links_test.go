package node

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

type fakeNetwork struct {
	standing atomic.Value
	asked    atomic.Int64
}

func (n *fakeNetwork) Standing(context.Context) (string, error) {
	n.asked.Add(1)
	standing, _ := n.standing.Load().(string)
	if standing == "" {
		return "", errors.New("tailscale does not run")
	}
	return standing, nil
}

type sleepyClock struct {
	slept atomic.Int64
}

func (c *sleepyClock) now() time.Time {
	return time.Now().Add(time.Duration(c.slept.Load()))
}

type lonelyNode struct {
	network fakeNetwork
	clock   sleepyClock
	tries   atomic.Int64
}

func keepTrying(t *testing.T, use func(node *lonelyNode)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		node := &lonelyNode{}
		node.network.standing.Store("[100.64.0.9]")
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		go keeper{network: &node.network, logger: slog.New(slog.DiscardHandler), clock: node.clock.now}.keep(ctx, func(context.Context) error {
			node.tries.Add(1)
			return errors.New("the hub is away")
		})
		until.StillAfter(20 * time.Minute)
		use(node)
	})
}

func (n *lonelyNode) wantTryWithin(t *testing.T, limit time.Duration, sign func()) {
	t.Helper()
	tries := n.tries.Load()
	for n.tries.Load() == tries {
		until.StillAfter(time.Second)
	}
	until.StillAfter(time.Second)
	tries = n.tries.Load()
	sign()
	until.StillAfter(limit)
	if n.tries.Load() == tries {
		t.Fatalf("no new try within %v", limit)
	}
}

func TestANodeThatWaitsForTheHubTriesOnceAMinute(t *testing.T) {
	keepTrying(t, func(node *lonelyNode) {
		before := node.tries.Load()
		until.StillAfter(time.Hour)
		if tries := node.tries.Load() - before; tries < 50 || tries > 60 {
			t.Fatalf("tried %d times in an hour", tries)
		}
	})
}

func TestANodeTriesAtOnceAfterSleep(t *testing.T) {
	keepTrying(t, func(node *lonelyNode) {
		node.wantTryWithin(t, lookInterval, func() { node.clock.slept.Add(int64(time.Hour)) })
		tries := node.tries.Load()
		until.StillAfter(10 * time.Second)
		if node.tries.Load() < tries+2 {
			t.Fatal("the pauses did not start small again")
		}
	})
}

func TestANodeTriesAtOnceWhenTheNetworkIsBack(t *testing.T) {
	keepTrying(t, func(node *lonelyNode) {
		node.network.standing.Store("")
		until.StillAfter(2 * time.Minute)
		node.wantTryWithin(t, lookInterval, func() { node.network.standing.Store("[100.64.0.9]") })
		until.StillAfter(5 * time.Minute)
		node.wantTryWithin(t, lookInterval, func() { node.network.standing.Store("[100.64.0.10]") })
	})
}

func TestAComputerWithoutTailscaleSaysThatAndNotWhatFailed(t *testing.T) {
	t.Parallel()
	failed, off := errors.New("connection refused"), identity.AwayError("Tailscale does not run")
	for err, want := range map[error]error{nil: failed, errors.New("no right to ask"): failed, off: off} {
		if cause := (keeper{network: refusing{err}}).cause(t.Context(), failed); !errors.Is(cause, want) {
			t.Errorf("when Tailscale says %v, the reason is %v, want %v", err, cause, want)
		}
	}
}

type refusing struct{ err error }

func (r refusing) Standing(context.Context) (string, error) { return "", r.err }
