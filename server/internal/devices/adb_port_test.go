package devices

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const phoneADB = "100.64.0.2:5555"

func (b *bench) answersOnPort(_ context.Context, address netip.AddrPort) bool {
	b.asking.Lock()
	defer b.asking.Unlock()
	b.tried = append(b.tried, address.String())
	return slices.Contains(b.open, address.String())
}

func (b *bench) phoneReports(status int, body map[string]any) {
	b.t.Helper()
	caller := identity.Caller{DeviceID: phoneID, DeviceName: "phone"}
	api := coretest.Serve(b.t, b.service, caller)
	coretest.WantStatus(b.t, api.Put("/devices/"+phoneID+"/adb-port", body).Code, status)
}

func (b *bench) wantPort(used int, source string) {
	b.t.Helper()
	device, err := b.service.Find(b.t.Context(), phoneID)
	if err != nil || device.ADBPort != used {
		b.t.Fatalf("the port that is used = %d, %v, want %d", device.ADBPort, err, used)
	}
	found := b.device(phoneID).FoundADBPort
	if (found == nil) != (source == "") || (found != nil && found.Source != source) {
		b.t.Fatalf("found = %+v, want the source %q", found, source)
	}
}

func TestAPhoneReportsItsOwnPort(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.wantPort(0, "")
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 40123, "wirelessDebugging": true})
	bench.wantEvents(updated(phoneID))
	bench.wantPort(40123, foundByDevice)
	if found := bench.device(phoneID).FoundADBPort; !found.WirelessDebugging || found.FoundAt.IsZero() {
		t.Fatalf("found = %+v", found)
	}
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 40123, "wirelessDebugging": true})
	bench.wantEvents()
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 0})
	bench.wantEvents(updated(phoneID))
	bench.wantPort(0, "")
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 0})
	bench.wantEvents()

	bench.phoneReports(http.StatusUnprocessableEntity, map[string]any{"port": 65536})
	bench.phoneReports(http.StatusUnprocessableEntity, map[string]any{"port": -1})
	coretest.WantStatus(t, bench.api.Put("/devices/"+phoneID+"/adb-port", map[string]any{"port": 5555}).Code, http.StatusForbidden)
	bench.wantPort(0, "")
}

func TestATypedPortWinsUntilThePhoneSaysTheSame(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.change(phoneID, map[string]any{"adbPort": 6000})
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 5555})
	bench.wantPort(6000, foundByDevice)
	bench.change(phoneID, map[string]any{"adbPort": 0})
	bench.wantPort(5555, foundByDevice)

	bench.change(phoneID, map[string]any{"adbPort": 5555})
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 5555})
	bench.wantEvents(updated(phoneID))
	if typed := bench.device(phoneID).Config.ADBPort; typed != 0 {
		t.Fatalf("the typed port is still %d, so the next port of the phone would be ignored", typed)
	}
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 5556})
	bench.wantPort(5556, foundByDevice)
}

func (b *bench) checkPorts(open ...string) {
	b.t.Helper()
	b.open, b.tried = open, nil
	b.clock.advance(portCheckInterval)
	if err := b.service.checkUsualPorts(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func TestTheUsualPortIsFoundByTheHub(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server(), offline(peerOf("n4", "tablet", "android", "100.64.0.4")))
	bench.checkPorts(phoneADB)
	if !slices.Equal(bench.tried, []string{phoneADB}) {
		t.Fatalf("tried %q, want only the phone that is online", bench.tried)
	}
	bench.wantEvents(updated(phoneID))
	bench.wantPort(5555, foundByHub)
	if device, err := bench.service.Find(t.Context(), phoneID); err != nil || !device.ADBGuessed {
		t.Fatalf("device = %+v, %v, want a port that is only guessed", device, err)
	}
	bench.checkPorts(phoneADB)
	bench.wantEvents()

	bench.tried = nil
	if err := bench.service.checkUsualPorts(t.Context()); err != nil || len(bench.tried) != 0 {
		t.Fatalf("tried %q again at once, %v", bench.tried, err)
	}
	bench.checkPorts()
	bench.wantEvents(updated(phoneID))
	bench.wantPort(0, "")
}

func TestTheHubTrustsThePhoneAndTheOwnerMore(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.checkPorts(phoneADB)
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 40123, "wirelessDebugging": true})
	bench.checkPorts(phoneADB)
	if len(bench.tried) != 0 {
		t.Fatalf("tried %q although the phone said its port", bench.tried)
	}
	bench.wantPort(40123, foundByDevice)
	if device, err := bench.service.Find(t.Context(), phoneID); err != nil || device.ADBGuessed {
		t.Fatalf("device = %+v, %v, want a port that the phone said", device, err)
	}
	bench.phoneReports(http.StatusNoContent, map[string]any{"port": 0})
	bench.change(phoneID, map[string]any{"adbPort": 6000})
	bench.checkPorts(phoneADB)
	if len(bench.tried) != 0 {
		t.Fatalf("tried %q although a port was typed", bench.tried)
	}
}
