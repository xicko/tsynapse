package devices

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestAPhoneTellsItsStorageAndSinceWhenItRuns(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	report := func(deviceID string, free, total, uptime int64) int {
		body := map[string]any{"freeBytes": free, "totalBytes": total, "uptimeSeconds": uptime}
		return bench.api.Put("/devices/"+deviceID+"/phone-state", body).Code
	}
	if bench.device(laptopID).PhoneState != nil {
		t.Fatal("a device has a state that nobody reported")
	}

	coretest.WantStatus(t, report(laptopID, 20e9, 128e9, 3600), http.StatusNoContent)
	bench.wantEvents(updated(laptopID))
	now := bench.clock.read()
	want := PhoneState{FreeBytes: 20e9, TotalBytes: 128e9, StartedAt: now.Add(-time.Hour), MeasuredAt: now}
	wantState := func() {
		t.Helper()
		got := bench.device(laptopID).PhoneState
		if got == nil || got.FreeBytes != want.FreeBytes || got.TotalBytes != want.TotalBytes ||
			!got.StartedAt.Equal(want.StartedAt) || !got.MeasuredAt.Equal(want.MeasuredAt) {
			t.Fatalf("state = %+v, want %+v", got, want)
		}
	}
	wantState()

	coretest.WantStatus(t, report(phoneID, 1, 2, 3), http.StatusForbidden)
	coretest.WantStatus(t, report(laptopID, 3, 2, 1), http.StatusUnprocessableEntity)
	coretest.WantStatus(t, report(laptopID, 0, 0, 1), http.StatusUnprocessableEntity)
	coretest.WantStatus(t, report(laptopID, 1, 2, -1), http.StatusUnprocessableEntity)
	wantState()

	bench.api = coretest.Serve(t, bench.service, identity.Caller{Login: "you@example.com", DeviceID: phoneID})
	if bench.device(laptopID).PhoneState != nil {
		t.Fatal("somebody else sees the state of a phone")
	}
}
