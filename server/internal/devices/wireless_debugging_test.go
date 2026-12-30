package devices

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func askForDebugging(deviceID string) string {
	return "/devices/" + deviceID + "/wireless-debugging"
}

func (b *bench) wantDebuggingOff(want bool) {
	b.t.Helper()
	device, err := b.service.Find(b.t.Context(), phoneID)
	if err != nil || device.DebuggingIsOff != want {
		b.t.Fatalf("wireless debugging is off = %t, %v, want %t", device.DebuggingIsOff, err, want)
	}
	if shown := b.device(phoneID).DebuggingIsOff; shown != want {
		b.t.Fatalf("the device says that it is off = %t, want %t", shown, want)
	}
}

func (b *bench) allowComputer() {
	b.t.Helper()
	if _, err := b.pool.Exec(b.t.Context(), "INSERT INTO device_adb_grants (device_id, node_id, allowed_at) VALUES ($1, $1, now())", phoneID); err != nil {
		b.t.Fatal(err)
	}
}

func TestAPhoneThatNoComputerControlledIsNotCalledOff(t *testing.T) {
	t.Parallel()
	b := newBench(t, phone())
	b.phoneReports(http.StatusNoContent, map[string]any{"port": 0, "wirelessDebuggingIsOff": true})
	b.wantDebuggingOff(false)
	b.wantEvents()
}

func TestAPhoneSaysThatWirelessDebuggingWentOff(t *testing.T) {
	t.Parallel()
	b := newBench(t, phone())
	b.allowComputer()
	off := map[string]any{"port": 0, "wirelessDebuggingIsOff": true}
	b.phoneReports(http.StatusNoContent, map[string]any{"port": 40123, "wirelessDebugging": true})
	b.wantDebuggingOff(false)
	b.events.take()

	b.phoneReports(http.StatusNoContent, off)
	b.wantDebuggingOff(true)
	b.wantPort(0, "")
	b.wantEvents(updated(phoneID))
	b.phoneReports(http.StatusNoContent, off)
	b.wantEvents()
	if withdrawn := b.Push.Withdrawn(); len(withdrawn) > 0 {
		t.Fatalf("the message went away before the phone was open: %v", withdrawn)
	}

	b.phoneReports(http.StatusNoContent, map[string]any{"port": 41237, "wirelessDebugging": true})
	b.wantDebuggingOff(false)
	b.wantPort(41237, foundByDevice)
	b.wantEvents(updated(phoneID))
	if withdrawn := b.Push.Withdrawn(); !slices.Equal(withdrawn, []string{wirelessDebuggingKey + phoneID}) {
		t.Fatalf("withdrawn = %v", withdrawn)
	}

	b.phoneReports(http.StatusNoContent, off)
	b.phoneReports(http.StatusNoContent, map[string]any{"port": 0})
	b.wantDebuggingOff(false)
}

func TestAPhoneThatHidesTheSwitchSaysSo(t *testing.T) {
	t.Parallel()
	b := newBench(t, phone())
	b.allowComputer()
	wantMayBeOn := func(want bool) {
		t.Helper()
		found, err := b.service.Find(t.Context(), phoneID)
		if shown := b.device(phoneID).DebuggingMayBeOn; err != nil || found.DebuggingMayBeOn != want || shown != want {
			t.Fatalf("it may be on = %t, shown %t, %v, want %t", found.DebuggingMayBeOn, shown, err, want)
		}
	}
	unsure := map[string]any{"port": 0, "wirelessDebuggingIsOff": true, "wirelessDebuggingMayBeOn": true}
	b.phoneReports(http.StatusNoContent, unsure)
	b.wantDebuggingOff(true)
	wantMayBeOn(true)
	b.wantEvents(updated(phoneID))
	b.phoneReports(http.StatusNoContent, unsure)
	b.wantEvents()

	b.phoneReports(http.StatusNoContent, map[string]any{"port": 0, "wirelessDebuggingIsOff": true})
	wantMayBeOn(false)
	b.wantEvents(updated(phoneID))
	if withdrawn := b.Push.Withdrawn(); len(withdrawn) > 0 {
		t.Fatalf("the message went away while it is off: %v", withdrawn)
	}
	b.phoneReports(http.StatusNoContent, unsure)
	b.phoneReports(http.StatusNoContent, map[string]any{"port": 41237, "wirelessDebugging": true})
	b.wantDebuggingOff(false)
	wantMayBeOn(false)
}

func TestAPhoneIsAskedToTurnWirelessDebuggingOn(t *testing.T) {
	t.Parallel()
	b, apps := newAccessBench(t)
	coretest.WantStatus(t, b.api.Post(askForDebugging(phoneID)).Code, http.StatusAccepted)
	sent := b.Push.Sent()
	if len(sent) != 1 {
		t.Fatalf("sent = %+v", sent)
	}
	message := sent[0]
	if message.OnlyDeviceID != phoneID || message.Category != core.CategoryDevices || message.Data["deviceId"] != phoneID ||
		message.Data["shows"] != core.ShowsWirelessDebugging || !message.ExpiresAt.Equal(b.clock.read().Add(wantedFor)) {
		t.Fatalf("sent = %+v", message)
	}

	apps.away = true
	coretest.WantStatus(t, b.api.Post(askForDebugging(phoneID)).Code, http.StatusConflict)
	coretest.WantStatus(t, b.api.Post(askForDebugging("nNOBODY")).Code, http.StatusNotFound)
	if sent := b.Push.Sent(); len(sent) != 1 {
		t.Fatalf("sent = %+v", sent)
	}
}
