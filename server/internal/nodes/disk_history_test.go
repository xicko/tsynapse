package nodes

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

func TestTheRoomOnTheDisksIsKeptForAWeek(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	now := time.Now().Truncate(time.Minute)
	h.fixture.Dependencies.Now = func() time.Time { return now }
	h.restart()
	h.fixture.Devices.Items = []core.Device{{ID: laptop.DeviceID, OwnerLogin: laptop.Login}}
	node := h.link(laptop)
	node.has(diskWith(700, 0))
	now = now.Add(keepsRoomFor + time.Minute)
	node.has(diskWith(613, 0), driveOfWindows(120, 0))
	now = now.Add(20 * time.Minute)
	node.has(diskWith(600, 0), driveOfWindows(120, 0))
	now = now.Add(10 * time.Minute)

	api := coretest.Serve(t, h.service, coretest.Caller)
	read := func(query string) DiskHistory {
		return coretest.Decode[DiskHistory](t, api.Get("/nodes/"+laptop.DeviceID+"/disk-history"+query).Body.Bytes())
	}
	history := read("?minutes=10080&step=10")
	if len(history.Disks) != 2 || history.Disks[0].Name != "" || history.Disks[1].Name != "C:" {
		t.Fatalf("the history has %+v", history.Disks)
	}
	var free []int64
	for _, room := range history.Disks[0].Items {
		free = append(free, room.FreeBytes/gigabyte)
	}
	if !slices.Equal(free, []int64{613, 600, 600}) {
		t.Errorf("the disk had %d GB", free)
	}
	coretest.WantStatus(t, api.Get("/nodes/nOTHER/disk-history").Code, http.StatusNotFound)
	h.fixture.Devices.Items[0].OwnerLogin = "you@example.com"
	coretest.WantStatus(t, api.Get("/nodes/"+laptop.DeviceID+"/disk-history").Code, http.StatusForbidden)
}

func TestTheRoomIsKnownBetweenTwoReports(t *testing.T) {
	t.Parallel()
	until := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	hour := span{from: until.Add(-time.Hour), until: until, step: time.Minute}
	for name, test := range map[string]struct {
		ages     []time.Duration
		isLinked bool
		want     []time.Duration
	}{
		"one report before the hour, still here":  {ages: []time.Duration{65}, isLinked: true, want: []time.Duration{60, 0}},
		"one report before the hour, off since":   {ages: []time.Duration{65}},
		"reports before and in the hour":          {ages: []time.Duration{120, 65, 10}, isLinked: true, want: []time.Duration{60, 10, 0}},
		"off at the beginning of the hour":        {ages: []time.Duration{90, 10}, isLinked: true, want: []time.Duration{10, 0}},
		"off since the last report":               {ages: []time.Duration{65, 30}, want: []time.Duration{60, 30}},
		"connected again, and silent for a while": {ages: []time.Duration{90}, isLinked: true},
	} {
		var rows []store.ListDiskRoomsRow
		for _, age := range test.ages {
			rows = append(rows, store.ListDiskRoomsRow{Minute: until.Add(-age * time.Minute), FreeBytes: gigabyte})
		}
		var ages []time.Duration
		for _, room := range hour.rooms(rows, test.isLinked) {
			ages = append(ages, until.Sub(room.At)/time.Minute)
		}
		if !slices.Equal(ages, test.want) {
			t.Errorf("%s: it knows the room %d minutes ago, want %d", name, ages, test.want)
		}
	}
}
