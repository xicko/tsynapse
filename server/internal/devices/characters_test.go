package devices

import (
	"fmt"
	"net/http"
	"testing"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func peersUpTo(count int) []*ipnstate.PeerStatus {
	peers := make([]*ipnstate.PeerStatus, 0, count)
	for number := range count {
		peers = append(peers, peerOf(fmt.Sprintf("peer-%02d", number), fmt.Sprintf("peer-%02d", number), "linux", fmt.Sprintf("100.64.1.%d", number+1)))
	}
	return peers
}

func (b *bench) characters() map[string]string {
	b.t.Helper()
	response := b.api.Get("/devices")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	worn := map[string]string{}
	for _, device := range coretest.Decode[DeviceList](b.t, response.Body.Bytes()).Items {
		worn[device.ID] = device.Config.Character
	}
	return worn
}

func wantAllDifferent(t *testing.T, worn map[string]string) {
	t.Helper()
	owners := map[string]string{}
	for deviceID, character := range worn {
		if other, taken := owners[character]; taken || character == "" {
			t.Errorf("%s has %q, like %q", deviceID, character, other)
		}
		owners[character] = deviceID
	}
}

func TestEveryDeviceHasItsOwnCharacterWhileThereAreEnough(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	peers := peersUpTo(len(characters) - 1)
	bench.sync(peers...)
	bench.wantEvents(synced())
	before := bench.characters()
	if len(before) != len(characters) {
		t.Fatalf("%d devices, want %d", len(before), len(characters))
	}
	wantAllDifferent(t, before)

	bench.sync(peers...)
	bench.wantEvents()

	bench.sync(append(peers, phone())...)
	after := bench.characters()
	for deviceID, character := range before {
		if after[deviceID] != character {
			t.Errorf("%s changed from %q to %q when another device came", deviceID, character, after[deviceID])
		}
	}
	if after[phoneID] == "" {
		t.Error("the device after the last free character has none")
	}
}

func TestACharacterWaitsForADeviceThatLeft(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	own := bench.device(phoneID).Config.Character
	bench.sync()
	bench.sync(server())
	bench.sync(server(), phone())
	if got := bench.device(phoneID).Config.Character; got != own {
		t.Errorf("the phone left with %q and came back with %q", own, got)
	}
	wantAllDifferent(t, bench.characters())
}

func TestTheOwnerChoosesACharacter(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	for _, choice := range []string{"none", "an-animal-of-a-newer-app", bench.device(serverID).Config.Character} {
		response := bench.api.Patch("/devices/"+phoneID+"/config", map[string]any{"character": choice})
		coretest.WantStatus(t, response.Code, http.StatusOK)
		bench.wantEvents(updated(phoneID))
		bench.change(phoneID, map[string]any{"alertsEnabled": choice == "none"})
		bench.sync(phone(), server())
		bench.wantEvents()
		if got := bench.device(phoneID).Config.Character; got != choice {
			t.Errorf("chose %q and has %q", choice, got)
		}
	}
	for _, refused := range []string{"", "Penguin", "../penguin", "a-name-that-is-longer-than-any-animal"} {
		response := bench.api.Patch("/devices/"+phoneID+"/config", map[string]any{"character": refused})
		coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
	}
}

func TestDevicesFromBeforeGetACharacterOnce(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.change(phoneID, map[string]any{"adbPort": 5555, "alertsEnabled": false})
	if _, err := bench.pool.Exec(t.Context(), "UPDATE device_configs SET character = ''"); err != nil {
		t.Fatal(err)
	}
	bench.sync(phone(), server())
	bench.wantEvents(synced())
	wantAllDifferent(t, bench.characters())
	if got := bench.device(phoneID).Config; got.ADBPort != 5555 || got.AlertsEnabled {
		t.Errorf("the config of the phone became %+v", got)
	}
	bench.sync(phone(), server())
	bench.wantEvents()
}
