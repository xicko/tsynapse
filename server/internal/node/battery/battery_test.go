package battery

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type sent struct {
	after    time.Duration
	level    int
	charging bool
}

type fakeHub struct {
	started time.Time
	answer  func() error
	reports []sent
}

func (h *fakeHub) Call(_ context.Context, method string, parameters, _ any) error {
	report, found := parameters.(nodelink.BatteryReport)
	if method != nodelink.MethodBatteryReport || !found || !report.MeasuredAt.Equal(time.Now()) || report.MeasuredAt.Location() != time.UTC {
		return errors.New("this is not a battery report")
	}
	h.reports = append(h.reports, sent{after: time.Since(h.started), level: report.Level, charging: report.Charging})
	if h.answer != nil {
		return h.answer()
	}
	return nil
}

type fakeBattery struct {
	mutex   sync.Mutex
	current reading
	err     error
}

func (b *fakeBattery) read(context.Context) (reading, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.current, b.err
}

func (b *fakeBattery) set(current reading) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.current, b.err = current, nil
}

func runFor(t *testing.T, battery *fakeBattery, hub *fakeHub, script func()) []sent {
	t.Helper()
	hub.started = time.Now()
	executor := &Executor{read: battery.read, logger: slog.New(slog.DiscardHandler)}
	ctx, stop := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- executor.Run(ctx, hub) }()
	synctest.Wait()
	script()
	synctest.Wait()
	stop()
	if err := until.Received(t, finished); err != nil {
		t.Fatalf("Run() = %v, which would drop the hub link", err)
	}
	return hub.reports
}

func pass(duration time.Duration) {
	until.StillAfter(duration)
}

func TestReportsOnChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		battery := &fakeBattery{current: reading{Level: 80}}
		got := runFor(t, battery, &fakeHub{}, func() {
			pass(time.Minute + time.Second)
			battery.set(reading{Level: 80, Charging: true})
			pass(time.Minute)
			battery.set(reading{Level: 81, Charging: true})
			pass(time.Minute)
		})
		want := []sent{{0, 80, false}, {90 * time.Second, 80, true}, {150 * time.Second, 81, true}}
		if !slices.Equal(got, want) {
			t.Fatalf("reports = %v, want %v", got, want)
		}
	})
}

func TestReportsAtLeastEveryFiveMinutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := runFor(t, &fakeBattery{current: reading{Level: 80}}, &fakeHub{}, func() { pass(time.Hour) })
		if len(got) < 13 || len(got) > 14 {
			t.Fatalf("sent %d reports in an hour", len(got))
		}
		for index := 1; index < len(got); index++ {
			if gap := got[index].after - got[index-1].after; gap > 5*time.Minute {
				t.Fatalf("%v passed between two reports", gap)
			}
		}
	})
}

func TestAFailedReportIsSentAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &fakeHub{}
		hub.answer = func() error {
			if len(hub.reports) < 3 {
				return nodelink.Errorf(nodelink.CodeNotFound, "not known yet")
			}
			return nil
		}
		got := runFor(t, &fakeBattery{current: reading{Level: 80}}, hub, func() { pass(2 * time.Minute) })
		want := []sent{{0, 80, false}, {30 * time.Second, 80, false}, {time.Minute, 80, false}}
		if !slices.Equal(got, want) {
			t.Fatalf("reports = %v, want %v", got, want)
		}
	})
}

func TestARefusedReportIsNotRepeatedAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &fakeHub{answer: func() error { return nodelink.Errorf(nodelink.CodeForbidden, "battery sync is off") }}
		got := runFor(t, &fakeBattery{current: reading{Level: 80}}, hub, func() { pass(4 * time.Minute) })
		if len(got) != 1 {
			t.Fatalf("reports = %v, want one", got)
		}
	})
}

func TestAnUnreadableBatteryIsNotReported(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		battery := &fakeBattery{err: errors.New("busy")}
		got := runFor(t, battery, &fakeHub{}, func() {
			pass(time.Minute + time.Second)
			battery.set(reading{Level: 55})
			pass(time.Minute)
		})
		if want := []sent{{90 * time.Second, 55, false}}; !slices.Equal(got, want) {
			t.Fatalf("reports = %v, want %v", got, want)
		}
	})
}

func TestAvailable(t *testing.T) {
	t.Parallel()
	battery := &fakeBattery{err: errNoBattery}
	executor := &Executor{read: battery.read}
	if err := executor.Available(t.Context()); !errors.Is(err, errNoBattery) {
		t.Fatalf("Available() = %v on a computer without a battery", err)
	}
	battery.set(reading{Level: 55})
	if err := executor.Available(t.Context()); err != nil {
		t.Fatalf("Available() = %v", err)
	}
	if executor.Capability() != nodelink.CapabilityBattery {
		t.Fatalf("Capability() = %q", executor.Capability())
	}
}
