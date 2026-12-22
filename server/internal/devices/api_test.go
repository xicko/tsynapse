package devices

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestMe(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	response := bench.api.Get("/me")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := Me{Login: "me@example.com", DisplayName: "Me", DeviceID: laptopID, DeviceName: "laptop.example.ts.net"}
	if got := coretest.Decode[Me](t, response.Body.Bytes()); got != want {
		t.Fatalf("me = %+v, want %+v", got, want)
	}
}

func TestListDevices(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	response := bench.api.Get("/devices")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if !strings.Contains(response.Body.String(), `"items":[]`) {
		t.Fatalf("an empty list is %s", response.Body)
	}

	bench.sync(server(), phone())
	response = bench.api.Get("/devices")
	listed := coretest.Decode[DeviceList](t, response.Body.Bytes()).Items
	if len(listed) != 3 || listed[0].ID != laptopID || listed[1].ID != phoneID || listed[2].ID != serverID {
		t.Fatalf("devices = %+v", listed)
	}
	if !listed[0].Current || listed[1].Current || listed[2].Current {
		t.Fatal("only the calling device may be current")
	}

	caller := identity.Caller{Login: "me@example.com", DeviceID: phoneID}
	response = coretest.Serve(t, bench.service, caller).Get("/devices")
	listed = coretest.Decode[DeviceList](t, response.Body.Bytes()).Items
	if listed[0].Current || !listed[1].Current {
		t.Fatal("current does not follow the caller")
	}
}

func TestUnknownDevice(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	coretest.WantStatus(t, bench.api.Get("/devices/n404").Code, http.StatusNotFound)
	coretest.WantStatus(t, bench.api.Patch("/devices/n404/config", map[string]any{"alertsEnabled": true}).Code, http.StatusNotFound)
	coretest.WantStatus(t, bench.api.Post("/devices/n404/wake").Code, http.StatusNotFound)
	bench.wantEvents()
}
