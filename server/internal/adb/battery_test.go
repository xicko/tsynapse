package adb

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	onCharger = `Current Battery Service state:
  AC powered: false
  USB powered: false
  Wireless powered: true
  Dock powered: false
  Max charging current: 0
  Charge counter: 3920000
  status: 5
  health: 2
  present: true
  level: 80
  scale: 100
  voltage: 4312
  temperature: 271
  technology: Li-ion
`
	heldAtLimit = "Current Battery Service state:\n  AC powered: true\n  status: 4\n  present: true\n  level: 57\n  scale: 100\n"
	olderTablet = "Current Battery Service state:\r\n  AC powered: false\r\n  USB powered: false\r\n  status: 3\r\n  present: true\r\n  level: 50\r\n  scale: 200\r\n"
	television  = "Current Battery Service state:\n  AC powered: true\n  status: 1\n  present: false\n  level: 0\n  scale: 0\n"

	readBattery = `a run ` + phoneSerial + ` ["shell" "dumpsys" "battery"]`
	connectOnA  = "a connect " + phoneSerial
)

func TestParseBattery(t *testing.T) {
	t.Parallel()
	for output, want := range map[string]nodelink.BatteryReport{
		onCharger:   {Level: 80, Charging: true},
		heldAtLimit: {Level: 57, Charging: true, Holding: true},
		olderTablet: {Level: 25},
		strings.Replace(heldAtLimit, "AC powered: true", "AC powered: false", 1): {Level: 57},
		strings.Replace(heldAtLimit, "level: 57", "level: 100", 1):               {Level: 100, Charging: true},
	} {
		if got, err := parseBattery(output); err != nil || got != want {
			t.Errorf("%q gave %+v, %v, want %+v", output, got, err, want)
		}
	}
	if _, err := parseBattery(television); !errors.Is(err, errNoBattery) {
		t.Errorf("a television gave %v", err)
	}
	for _, output := range []string{"", "Can't find service: battery\n", "  level: high\n  scale: 100\n", "  level: 5\n  scale: 0\n"} {
		if _, err := parseBattery(output); !errors.Is(err, errUnknownBattery) {
			t.Errorf("%q gave %v", output, err)
		}
	}
}

func saying(node *fakeNode, output string) *fakeNode {
	node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
		return nodelink.ADBResult{Output: output}, nil
	}
	return node
}

func withBattery(measuredAgo time.Duration) core.Device {
	device := phone
	device.BatterySync = true
	device.BatteryAt = time.Now().Add(-measuredAgo)
	return device
}

func afterFirstRound(t *testing.T, nodes map[string]*fakeNode, device func() core.Device, check func(service *Service, fixture *coretest.Fixture, fake *fakeNodes)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		service, fixture, fake := newService(nodes, device())
		service.learn(t.Context(), phone.ID, "a", stateReady)
		startService(t, service)
		until.StillAfter(batteryInterval)
		check(service, fixture, fake)
	})
}

func TestABatteryIsReadOverAnOpenConnection(t *testing.T) {
	t.Parallel()
	nodes := map[string]*fakeNode{"a": saying(listing(inState(stateReady)), onCharger)}
	old := func() core.Device { return withBattery(oldBattery) }
	afterFirstRound(t, nodes, old, func(_ *Service, fixture *coretest.Fixture, fake *fakeNodes) {
		wantConnects(t, fake, readBattery)
		reports := fixture.Devices.Batteries()
		if len(reports) != 1 || reports[0].DeviceID != phone.ID || reports[0].Level != 80 || !reports[0].Charging || !reports[0].MeasuredAt.Equal(time.Now()) {
			t.Errorf("reported %+v", reports)
		}
		if entries := fixture.Audit.Entries(); len(entries) != 0 {
			t.Errorf("the audit log has %+v", entries)
		}
	})
}

func TestAPhoneThatReportsItselfIsNotRead(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(device *core.Device){
		"a fresh report":   func(device *core.Device) { device.BatteryAt = time.Now() },
		"sync is off":      func(device *core.Device) { device.BatterySync = false },
		"offline":          func(device *core.Device) { device.Online = false },
		"not Android":      func(device *core.Device) { device.OS = "linux" },
		"without ADB port": func(device *core.Device) { device.ADBPort = 0 },
		"another person":   func(device *core.Device) { device.BelongsToOther = true },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			nodes := map[string]*fakeNode{"a": saying(listing(inState(stateReady)), onCharger)}
			device := func() core.Device {
				made := withBattery(24 * time.Hour)
				change(&made)
				return made
			}
			afterFirstRound(t, nodes, device, func(_ *Service, fixture *coretest.Fixture, fake *fakeNodes) {
				wantConnects(t, fake)
				if reports := fixture.Devices.Batteries(); len(reports) != 0 {
					t.Errorf("reported %+v", reports)
				}
			})
		})
	}
}

func TestAConnectionIsOpenedOnlyForAnOldBatteryAndByAnAllowedComputer(t *testing.T) {
	t.Parallel()
	linked := func() map[string]*fakeNode {
		return map[string]*fakeNode{
			"a": saying(listing().connectsAs(stateReady), onCharger),
			"b": listing().connectsAs(stateUnauthorized),
		}
	}
	afterFirstRound(t, linked(), func() core.Device { return withBattery(time.Hour) }, func(_ *Service, _ *coretest.Fixture, fake *fakeNodes) {
		wantConnects(t, fake)
	})
	afterFirstRound(t, linked(), func() core.Device { return withBattery(missingBattery) }, func(_ *Service, _ *coretest.Fixture, fake *fakeNodes) {
		wantConnects(t, fake, connectOnA, readBattery)
	})
	unreachable := linked()
	unreachable["a"] = listing()
	afterFirstRound(t, unreachable, func() core.Device { return withBattery(missingBattery) }, func(_ *Service, _ *coretest.Fixture, fake *fakeNodes) {
		wantConnects(t, fake, connectOnA)
		until.StillAfter(missingBattery - batteryInterval)
		wantConnects(t, fake)
		until.StillAfter(batteryInterval)
		wantConnects(t, fake, connectOnA)
	})
}

func TestADeviceWithoutABatteryIsAskedOnceADay(t *testing.T) {
	t.Parallel()
	nodes := map[string]*fakeNode{"a": saying(listing(inState(stateReady)), television)}
	never := func() core.Device { return withBattery(1000 * time.Hour) }
	afterFirstRound(t, nodes, never, func(_ *Service, fixture *coretest.Fixture, fake *fakeNodes) {
		wantConnects(t, fake, readBattery)
		until.StillAfter(noBatteryFor - batteryInterval)
		wantConnects(t, fake)
		until.StillAfter(batteryInterval)
		wantConnects(t, fake, readBattery)
		if reports := fixture.Devices.Batteries(); len(reports) != 0 {
			t.Errorf("reported %+v", reports)
		}
	})
}
