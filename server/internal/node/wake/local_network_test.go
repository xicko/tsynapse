package wake

import (
	"context"
	"log/slog"
	"net"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type silence struct{ net.Conn }

func (silence) Write(packet []byte) (int, error) { return len(packet), nil }

func (silence) Close() error { return nil }

func TestAMacTellsWhenItMayUseTheLocalNetwork(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var tries atomic.Int64
		var isAllowed atomic.Bool
		var log strings.Builder
		mac := (&networks{t: t}).executor("darwin", outletOf("home", "192.0.2.17/24", ""))
		mac.logger = slog.New(slog.NewTextHandler(&log, nil))
		mac.read = func(context.Context, *card) []nodelink.WakeCheck { return nil }
		mac.open = func(context.Context, outlet) (net.Conn, error) {
			tries.Add(1)
			if !isAllowed.Load() {
				return nil, syscall.EHOSTUNREACH
			}
			return silence{}, nil
		}
		hub := &hubOfReports{}
		ctx, stop := context.WithCancel(t.Context())
		mac.tryLocalNetwork(ctx)
		if err := mac.reportReadiness(ctx, hub); err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() { defer close(done); mac.followLocalNetwork(ctx, hub) }()

		until.StillAfter(2*untilAllowed + untilAllowed/2)
		if got := tries.Load(); got != 3 || strings.Count(log.String(), "Local Network") != 1 {
			t.Errorf("while it is refused it tried %d times and wrote %s", got, log.String())
		}
		isAllowed.Store(true)
		until.StillAfter(untilAllowed)
		if told := hub.takeReadiness(nil); len(told) != 2 || !strings.HasSuffix(told[0], wakesNobody) || strings.HasSuffix(told[1], wakesNobody) {
			t.Errorf("it told %q, first refused and then allowed", told)
		}
		until.StillAfter(3 * readInterval)
		if got := tries.Load(); got != 4 {
			t.Errorf("an allowed Mac tries again and again, %d times", got)
		}
		stop()
		<-done
	})
}

func TestAWakeThatIsRefusedIsRemembered(t *testing.T) {
	t.Parallel()
	home := outletOf("home", "192.0.2.17/24", "")
	for system, want := range map[string]bool{"darwin": true, "linux": false} {
		networks := newNetworks(t, "home")
		networks.broken["home"] = syscall.EHOSTUNREACH
		executor := networks.executor(system, home)
		if _, err := send(t, executor, wakeOn()); err == nil || executor.isRefused.Load() != want {
			t.Errorf("%s: after %v it is refused: %v", system, err, executor.isRefused.Load())
		}
		delete(networks.broken, "home")
		if _, err := send(t, executor, wakeOn()); err != nil || executor.isRefused.Load() {
			t.Errorf("%s: after %v it is still refused", system, err)
		}
	}
}

func TestAMacTriesTheLocalNetworkWithAPacketForItself(t *testing.T) {
	t.Parallel()
	networks := newNetworks(t, "home")
	own := surveyOf(outletOf("home", "192.0.2.17/24", ""))
	own.cards[0].address = hardwareAddress(t, "00:00:5e:00:53:07")
	executor := networks.executor("darwin")
	executor.look = func(context.Context) (survey, error) { return own, nil }
	executor.tryLocalNetwork(t.Context())
	want, err := magicPacket("00:00:5e:00:53:07")
	if err != nil {
		t.Fatal(err)
	}
	if len(own.usable()) == 0 {
		t.Fatal("the example has no usable card")
	}
	if got := networks.received("home"); string(got) != string(want) {
		t.Errorf("it sent %x", got)
	}
}
