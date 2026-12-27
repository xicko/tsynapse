package devices

import (
	"context"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

type habits map[string]bool

func (h habits) WasAlwaysOn(_ context.Context, deviceID string, _ time.Time) (bool, error) {
	return h[deviceID], nil
}

func (b *bench) gone(deviceID string) core.Finding {
	b.t.Helper()
	for _, finding := range b.look(goneKind) {
		if finding.DeviceID == deviceID {
			return finding
		}
	}
	return core.Finding{}
}

func (b *bench) minutesWithout(minutes int) {
	b.t.Helper()
	for range minutes {
		b.clock.advance(time.Minute)
		b.sync(phone(), offline(server()))
	}
}

func TestAComputerThatIsAlwaysOnIsMissed(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.service.UseHabits(habits{serverID: true})
	bench.minutesWithout(5)
	if early := bench.gone(serverID); early.Level != 0 || early.Keeps != 1 {
		t.Fatalf("after 5 minutes it finds %+v", early)
	}
	bench.minutesWithout(6)
	if missed := bench.gone(serverID); missed.Level != 1 || !missed.Sure || missed.Title.String() != "server should be on, but is offline" {
		t.Fatalf("after 11 minutes it finds %+v", missed)
	}
	if other := bench.gone(phoneID); other.Level != 0 {
		t.Fatalf("a phone that is on gives %+v", other)
	}
	bench.sync(phone(), server())
	bench.sync(phone(), server())
	if back := bench.gone(serverID); back.Level != 0 || back.Keeps != 0 || back.Over.String() != "server is on again." {
		t.Fatalf("when it is back it finds %+v", back)
	}
	bench.wantAlerts()
}

func TestTheOwnerDecidesWhichComputerIsMissed(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.service.UseHabits(habits{serverID: true})
	bench.change(serverID, map[string]any{"alwaysOn": alwaysOnNo})
	bench.minutesWithout(12)
	if found := bench.gone(serverID); found.DeviceID != "" {
		t.Fatalf("a computer that may be off gives %+v", found)
	}
	bench.wantAlerts("server: Now offline")
	bench.service.UseHabits(habits{})
	bench.change(serverID, map[string]any{"alwaysOn": alwaysOnYes})
	if found := bench.gone(serverID); found.Level != 1 {
		t.Fatalf("a computer that has to be on gives %+v", found)
	}
	bench.change(serverID, map[string]any{"alwaysOn": alwaysOnAutomatic})
	if found := bench.gone(serverID); found.Level != 0 || found.Keeps != 1 {
		t.Fatalf("a computer that is often off gives %+v", found)
	}
}

func TestAComputerThatWasTurnedOffFromTheAppIsNotMissed(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.service.UseHabits(habits{serverID: true})
	bench.leaves("shut-down")
	bench.minutesWithout(12)
	if found := bench.gone(serverID); found.DeviceID != "" {
		t.Fatalf("it gives %+v", found)
	}
	bench.wantAlerts()
}
