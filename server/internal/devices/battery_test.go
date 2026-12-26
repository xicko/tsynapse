package devices

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const beforeTheCalendar = "0000-01-01T00:00:00+14:00"

func report(level int, charging bool, measuredAt time.Time) map[string]any {
	return map[string]any{"level": level, "charging": charging, "measuredAt": measuredAt}
}

func (b *bench) reportBattery(status int, body map[string]any) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.api.Put("/devices/"+laptopID+"/battery", body).Code, status)
}

func (b *bench) wantBattery(want Battery) {
	b.t.Helper()
	got := b.device(laptopID).Battery
	if got == nil || got.Level != want.Level || got.Charging != want.Charging || got.Holding != want.Holding || !got.MeasuredAt.Equal(want.MeasuredAt) {
		b.t.Fatalf("battery = %+v, want %+v", got, want)
	}
}

func TestReportBattery(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	now := bench.clock.read()
	first := now.Add(-2 * time.Minute)

	bench.reportBattery(http.StatusNoContent, report(80, true, first))
	bench.wantBattery(Battery{Level: 80, Charging: true, MeasuredAt: first})
	bench.wantEvents(updated(laptopID))

	bench.reportBattery(http.StatusNoContent, report(80, true, first))
	bench.wantEvents()

	bench.reportBattery(http.StatusNoContent, report(90, false, first.Add(-time.Second)))
	bench.wantBattery(Battery{Level: 80, Charging: true, MeasuredAt: first})
	bench.wantEvents()

	bench.reportBattery(http.StatusNoContent, report(80, true, first.Add(time.Minute)))
	bench.wantBattery(Battery{Level: 80, Charging: true, MeasuredAt: first.Add(time.Minute)})
	bench.wantEvents(updated(laptopID))

	bench.reportBattery(http.StatusNoContent, report(0, false, now))
	bench.wantBattery(Battery{Level: 0, Charging: false, MeasuredAt: now})
	bench.wantEvents(updated(laptopID))
	if bench.device(phoneID).Battery != nil {
		t.Fatal("another device received the battery")
	}
}

func TestABatteryThatIsHeldSaysSo(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	measuredAt := bench.clock.read()
	held := report(57, true, measuredAt)
	held["holding"] = true

	bench.reportBattery(http.StatusNoContent, report(57, true, measuredAt))
	bench.wantBattery(Battery{Level: 57, Charging: true, MeasuredAt: measuredAt})
	bench.wantEvents(updated(laptopID))
	bench.reportBattery(http.StatusNoContent, held)
	bench.wantBattery(Battery{Level: 57, Charging: true, Holding: true, MeasuredAt: measuredAt})
	bench.wantEvents(updated(laptopID))

	held["charging"] = false
	bench.reportBattery(http.StatusNoContent, held)
	bench.wantBattery(Battery{Level: 57, MeasuredAt: measuredAt})
}

func TestAnOlderBatteryFromAFastClockIsIgnored(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	ahead := bench.clock.read().Add(clockTolerance)
	bench.reportBattery(http.StatusNoContent, report(50, false, ahead))
	bench.wantEvents(updated(laptopID))

	bench.clock.advance(time.Second)
	bench.reportBattery(http.StatusNoContent, report(90, true, ahead.Add(-time.Minute)))
	bench.wantBattery(Battery{Level: 50, MeasuredAt: ahead})
	bench.wantEvents()

	bench.reportBattery(http.StatusNoContent, report(49, false, ahead.Add(time.Second)))
	bench.wantBattery(Battery{Level: 49, MeasuredAt: ahead.Add(time.Second)})
}

func TestBatteryFromAWrongClockDoesNotBlockLaterReports(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	now := bench.clock.read()
	bench.reportBattery(http.StatusUnprocessableEntity, report(50, false, now.Add(24*time.Hour)))
	bench.reportBattery(http.StatusUnprocessableEntity, report(50, false, now.Add(clockTolerance+time.Second)))
	bench.wantEvents()
	if bench.device(laptopID).Battery != nil {
		t.Fatal("a battery from the future was stored")
	}
	bench.reportBattery(http.StatusNoContent, report(49, false, now))
	bench.wantBattery(Battery{Level: 49, MeasuredAt: now})
}

func TestBatteryFromBeforeTheCalendarDoesNotBreakTheDevices(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	body := map[string]any{"level": 5, "charging": false, "measuredAt": beforeTheCalendar}
	bench.reportBattery(http.StatusUnprocessableEntity, body)
	response := bench.api.Get("/devices")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if listed := coretest.Decode[DeviceList](t, response.Body.Bytes()).Items; len(listed) != 2 || listed[0].Battery != nil {
		t.Fatalf("devices = %+v", listed)
	}
}

func TestOnlyTheDeviceItselfReportsItsBattery(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	body := report(80, true, bench.clock.read())
	coretest.WantStatus(t, bench.api.Put("/devices/"+phoneID+"/battery", body).Code, http.StatusForbidden)
	coretest.WantStatus(t, bench.api.Put("/devices/n404/battery", body).Code, http.StatusForbidden)
	if bench.device(phoneID).Battery != nil {
		t.Fatal("a refused battery was stored")
	}
	bench.wantEvents()
}

func TestRefusedBattery(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	now := bench.clock.read()
	bench.reportBattery(http.StatusNotFound, report(80, true, now))
	bench.sync(phone())
	bench.events.take()

	bench.reportBattery(http.StatusUnprocessableEntity, report(101, true, now))
	bench.reportBattery(http.StatusUnprocessableEntity, report(-1, true, now))
	bench.reportBattery(http.StatusUnprocessableEntity, report(80, true, time.Time{}))
	bench.reportBattery(http.StatusUnprocessableEntity, map[string]any{"level": 80, "charging": true})

	bench.change(laptopID, map[string]any{"batterySyncEnabled": false})
	bench.reportBattery(http.StatusConflict, report(80, true, now))
	bench.wantEvents()
	if bench.device(laptopID).Battery != nil {
		t.Fatal("a refused battery was stored")
	}

	bench.change(laptopID, map[string]any{"batterySyncEnabled": true})
	bench.reportBattery(http.StatusNoContent, report(80, true, now))
	bench.wantBattery(Battery{Level: 80, Charging: true, MeasuredAt: now})
}

func TestRacingBatteryReportsKeepTheNewest(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	start := bench.clock.read().Add(-time.Hour)
	var group sync.WaitGroup
	for minute := range 20 {
		group.Go(func() {
			bench.api.Put("/devices/"+laptopID+"/battery", report(minute, false, start.Add(time.Duration(minute)*time.Minute)))
		})
	}
	group.Wait()
	bench.wantBattery(Battery{Level: 19, MeasuredAt: start.Add(19 * time.Minute)})
}

func TestNodeReportsItsBattery(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	now := bench.clock.read()
	send := func(nodeID string, body any) error {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		_, err = bench.service.LinkHandlers(nodeID)[nodelink.MethodBatteryReport](t.Context(), encoded, nil)
		return err
	}

	if err := send(laptopID, nodelink.BatteryReport{Level: 64, Charging: true, MeasuredAt: now}); err != nil {
		t.Fatal(err)
	}
	bench.wantBattery(Battery{Level: 64, Charging: true, MeasuredAt: now})
	bench.wantEvents(updated(laptopID))

	bench.change(phoneID, map[string]any{"batterySyncEnabled": false})
	refused := []struct {
		nodeID string
		body   any
		code   nodelink.Code
	}{
		{laptopID, "80%", nodelink.CodeInvalid},
		{laptopID, nodelink.BatteryReport{Level: 200, MeasuredAt: now}, nodelink.CodeInvalid},
		{laptopID, nodelink.BatteryReport{Level: 20}, nodelink.CodeInvalid},
		{laptopID, map[string]any{"level": 20, "measuredAt": beforeTheCalendar}, nodelink.CodeInvalid},
		{laptopID, nodelink.BatteryReport{Level: 20, MeasuredAt: now.Add(time.Hour)}, nodelink.CodeInvalid},
		{"n404", nodelink.BatteryReport{Level: 20, MeasuredAt: now}, nodelink.CodeNotFound},
		{phoneID, nodelink.BatteryReport{Level: 20, MeasuredAt: now}, nodelink.CodeForbidden},
	}
	for _, test := range refused {
		if err := send(test.nodeID, test.body); !nodelink.HasCode(err, test.code) {
			t.Errorf("%s sent %v and got %v, want %s", test.nodeID, test.body, err, test.code)
		}
	}
	bench.wantEvents()
}
