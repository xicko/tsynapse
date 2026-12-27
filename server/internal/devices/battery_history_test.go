package devices

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (b *bench) levels() (levels []int) {
	b.t.Helper()
	answer := b.api.Get("/devices/" + laptopID + "/battery-history")
	coretest.WantStatus(b.t, answer.Code, http.StatusOK)
	for _, moment := range coretest.Decode[BatteryHistory](b.t, answer.Body.Bytes()).Items {
		levels = append(levels, moment.Level)
	}
	return levels
}

func TestTheWayOfABatteryIsKeptForAWeek(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	now := bench.clock.read()
	for _, told := range []struct {
		level    int
		charging bool
		age      time.Duration
	}{
		{level: 99, age: keepsBatteryFor + time.Hour},
		{level: 80, age: 5 * time.Hour},
		{level: 80, age: 4*time.Hour + 30*time.Minute},
		{level: 80, age: 3 * time.Hour},
		{level: 80, charging: true, age: 2*time.Hour + 50*time.Minute},
		{level: 85, charging: true, age: time.Hour},
		{level: 84, age: time.Hour},
	} {
		bench.reportBattery(http.StatusNoContent, report(told.level, told.charging, now.Add(-told.age)))
	}
	if levels := bench.levels(); !slices.Equal(levels, []int{80, 80, 80, 84}) {
		t.Errorf("the battery had %d", levels)
	}

	coretest.WantStatus(t, bench.api.Patch("/devices/"+laptopID+"/config", map[string]any{"batterySyncEnabled": false}).Code, http.StatusOK)
	if levels := bench.levels(); len(levels) != 0 {
		t.Errorf("a device that no longer tells its battery still has %d", levels)
	}
}

func TestOnlyTheOwnerSeesTheWayOfABattery(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	api := coretest.Serve(t, bench.service, identity.Caller{Login: "friend@example.com", DeviceID: "n9"})
	coretest.WantStatus(t, api.Get("/devices/"+laptopID+"/battery-history").Code, http.StatusForbidden)
}
