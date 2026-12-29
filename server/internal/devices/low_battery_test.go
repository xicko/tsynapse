package devices

import (
	"net/http"
	"testing"
	"time"
)

func (b *bench) reports(level int, charging bool) {
	b.t.Helper()
	b.clock.advance(time.Minute)
	b.reportBattery(http.StatusNoContent, report(level, charging, b.clock.read()))
}

func TestABatteryIsLowUntilItWasCharged(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	want := func(when string, level, keeps int32) {
		t.Helper()
		if found := bench.look(batteryKind)[laptopID]; found.Level != level || found.Keeps != keeps {
			t.Errorf("%s it finds %+v", when, found)
		}
	}
	bench.reports(lowBattery+1, false)
	want("above the limit", 0, 1)
	bench.reports(lowBattery, false)
	want("at the limit", 1, 1)
	bench.reports(lowBattery, true)
	want("as soon as it charges", 0, 1)
	bench.reports(chargedAgain+1, true)
	want("when it is charged", 0, 0)
}

func TestAnOldLevelIsNoNews(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.reports(3, false)
	bench.clock.advance(lowBatteryIsNews + time.Minute)
	if found := bench.look(batteryKind)[laptopID]; found.Level != 0 || found.Keeps != 1 {
		t.Errorf("hours later it finds %+v", found)
	}
	bench.clock.advance(lowBatteryLasts)
	if found, isFound := bench.look(batteryKind)[laptopID]; isFound {
		t.Errorf("a day later it finds %+v", found)
	}
}

func TestADeviceWithoutMessagesHasNoLowBattery(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.reports(3, false)
	bench.change(laptopID, map[string]any{"alertsEnabled": false})
	if found, isFound := bench.look(batteryKind)[laptopID]; isFound {
		t.Errorf("it finds %+v", found)
	}
}
