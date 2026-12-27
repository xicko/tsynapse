package push

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func announcedOn(t *testing.T, api humatest.TestAPI) []Announcement {
	t.Helper()
	response := api.Get("/announcements")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	var page core.Page[Announcement]
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	return page.Items
}

func (h *harness) mustSend(t *testing.T, message core.Message) {
	t.Helper()
	if err := h.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
}

func wantAnnounced(t *testing.T, api humatest.TestAPI, want ...string) {
	t.Helper()
	bodies := []string{}
	for _, one := range announcedOn(t, api) {
		bodies = append(bodies, one.Body)
	}
	if !slices.Equal(bodies, want) {
		t.Fatalf("the computer finds %q, want %q", bodies, want)
	}
}

func TestAComputerFindsWhatNoOtherListHas(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config = config.Hub{}
	heard := running.listen()
	api := coretest.Serve(t, running.Service, coretest.Caller)
	printer := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n9", DeviceName: "printer.example.ts.net"})

	running.mustSend(t, core.Message{Title: wording.AsIs("printer"), Body: wording.AsIs("went offline"), Category: "devices", Key: "device:n9", OnlyPushed: true, ExcludeDeviceID: "n9", Data: map[string]string{"deviceId": "n9"}})
	running.mustSend(t, core.Message{Title: wording.AsIs("phone"), Body: wording.AsIs("a note"), Category: "note", Key: "note:1"})
	running.mustSend(t, core.Message{Title: wording.AsIs("Hello"), Body: wording.AsIs("to everybody"), Category: "broadcast", OnlyPushed: true})
	wantAnnounced(t, api, "to everybody", "went offline")
	wantAnnounced(t, printer, "to everybody")
	if found := announcedOn(t, api)[1]; found.Data["deviceId"] != "n9" || found.Category != "devices" || found.Key != "device:n9" {
		t.Fatalf("the alert is %+v", found)
	}
	if told := heard.Published(); !slices.Equal(told, []events.Type{events.MessageAnnounced, events.MessageAnnounced}) {
		t.Fatalf("published %v", told)
	}

	running.mustSend(t, core.Message{Title: wording.AsIs("printer"), Body: wording.AsIs("came back"), Category: "devices", Key: "device:n9", OnlyPushed: true})
	wantAnnounced(t, api, "came back", "to everybody")
	reads(t, api, coretest.Caller.DeviceID, "device:n9")
	wantAnnounced(t, api, "to everybody")
}

func TestAnAnnouncementEndsWithItsUse(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	api := coretest.Serve(t, running.Service, coretest.Caller)
	now := time.Now()
	running.mustSend(t, core.Message{Body: wording.AsIs("for an hour"), Key: "device:n9", OnlyPushed: true, ExpiresAt: now.Add(time.Hour)})
	running.mustSend(t, core.Message{Body: wording.AsIs("nothing new"), Key: "session:1", OnlyPushed: true, ExpiresAt: now.Add(3 * time.Hour)})
	running.dependencies.Now = func() time.Time { return now.Add(2 * time.Hour) }
	wantAnnounced(t, api, "nothing new")
	running.mustSend(t, core.Message{Body: wording.AsIs("finished"), Key: "session:1", OnComputers: true})
	wantAnnounced(t, api)
}
