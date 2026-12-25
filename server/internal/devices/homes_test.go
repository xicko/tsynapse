package devices

import (
	"net/http"
	"testing"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	otherLogin = "friend@example.com"
	nowhereID  = "01900000-0000-7000-8000-000000000009"
)

func (t *town) atHome() string {
	t.t.Helper()
	t.put(laptopAddress, firstPublic, "192.168.7.20")
	t.put(phoneAddress, firstPublic, "192.168.7.23")
	t.look()
	home := t.wantTogether(laptopID, phoneID)
	t.wantHome(laptopID)
	t.events.take()
	return home
}

func (t *town) wantHome(deviceIDs ...string) {
	t.t.Helper()
	for _, deviceID := range deviceIDs {
		if place := t.placeOf(deviceID); !place.IsHome {
			t.t.Fatalf("%s is at %+v, want home", deviceID, place)
		}
	}
}

func (t *town) wantNoHome(deviceIDs ...string) {
	t.t.Helper()
	for _, deviceID := range deviceIDs {
		if place := t.placeOf(deviceID); place.IsHome {
			t.t.Fatalf("%s is at %+v, want another place than home", deviceID, place)
		}
	}
}

func (t *town) say(placeID string, change map[string]any) {
	t.t.Helper()
	response := t.api.Patch("/places/"+placeID, change)
	coretest.WantStatus(t.t, response.Code, http.StatusNoContent)
	t.wantEvents(synced())
}

func TestHomeIsWhereTheHubAndAPhoneAre(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), tv(), phone(), tablet())
	town.put(serverAddress, secondPublic, "192.168.9.40")
	town.put(tvAddress, secondPublic, "192.168.9.50")
	town.put(tabletAddress, secondPublic, "192.168.9.24")
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.look()
	town.wantHome(serverID, tvID, tabletID)
	town.wantNoHome(laptopID)

	home := town.atHome()
	town.wantNoHome(serverID, tvID, tabletID)

	town.put(phoneAddress, secondPublic, "192.168.9.23")
	town.look()
	town.wantTogether(phoneID, serverID)
	town.wantHome(laptopID)
	town.wantNoHome(phoneID)

	town.put(laptopAddress, "198.51.100.99", "192.168.7.20")
	town.start()
	town.look()
	town.wantHome(laptopID)
	if got := town.placeOf(laptopID).ID; got != home {
		t.Fatalf("home was %s and is %s now", home, got)
	}
}

func TestAHomeWithoutTheHubNeedsAPhoneAndAComputer(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), tablet(), server(), tv())
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.put(tabletAddress, firstPublic, "192.168.7.24")
	town.put(serverAddress, secondPublic, "10.0.0.40")
	town.put(tvAddress, secondPublic, "10.0.0.50")
	town.look()
	town.wantNoHome(phoneID, tabletID, serverID, tvID)

	town.put(tvAddress, firstPublic, "192.168.7.50")
	town.look()
	town.wantHome(phoneID, tabletID, tvID)
	town.wantNoHome(serverID)
}

func TestAHomeOfSomebodyElseIsNotTheHomeOfTheHub(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), tv(), tablet())
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.put(tvAddress, firstPublic, "192.168.7.50")
	town.sync(town.peers...)
	if _, err := town.pool.Exec(t.Context(), "UPDATE devices SET owner_login = $1 WHERE id = $2", otherLogin, phoneID); err != nil {
		t.Fatal(err)
	}
	if err := town.service.locate(t.Context()); err != nil {
		t.Fatal(err)
	}
	var homes int
	if err := town.pool.QueryRow(t.Context(), "SELECT count(*) FROM places").Scan(&homes); err != nil || homes != 0 {
		t.Fatalf("%d places are kept, %v", homes, err)
	}
}

func TestWhatTheOwnerSaysAboutAPlaceWins(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	home := town.atHome()

	town.say(home, map[string]any{"name": "  The\tflat ", "home": "no"})
	town.start()
	town.look()
	if got := town.placeOf(phoneID); got.Name != "The flat" || got.IsHome || !got.HomeChosen {
		t.Fatalf("place = %+v", got)
	}

	town.say(home, map[string]any{"home": "automatic"})
	if got := town.placeOf(phoneID); got.Name != "The flat" || !got.IsHome || got.HomeChosen {
		t.Fatalf("place = %+v", got)
	}

	town.say(home, map[string]any{"name": ""})
	if got := town.placeOf(phoneID); got.Name != "" || !got.IsHome {
		t.Fatalf("place = %+v", got)
	}
	town.look()
	town.wantEvents()
}

func TestAPlaceThatEveryoneLeftIsRecognised(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	home := town.atHome()
	town.put(phoneAddress, firstPublic, "192.168.179.5")
	town.look()
	guests := town.placeOf(phoneID).ID
	town.wantNoHome(phoneID)
	town.events.take()
	town.say(guests, map[string]any{"name": "Guest Wi-Fi", "home": "yes"})
	town.wantHome(phoneID, laptopID)

	town.put(phoneAddress, secondPublic, "10.45.3.2")
	town.look()
	town.wantNowhere(phoneID)
	town.put(phoneAddress, secondPublic, "192.168.50.5")
	town.look()
	town.wantNoHome(phoneID)

	town.put(phoneAddress, secondPublic, "192.168.179.5")
	town.start()
	town.look()
	if got := town.placeOf(phoneID); got.ID != guests || got.Name != "Guest Wi-Fi" || !got.IsHome {
		t.Fatalf("place = %+v, want %s", got, guests)
	}
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	if back := town.wantTogether(phoneID, laptopID); back != home {
		t.Fatalf("home was %s and is %s now", home, back)
	}

	town.clock.advance(placeMemory - 10*placeInterval)
	town.look()
	town.wantKept(2)
	town.clock.advance(20 * placeInterval)
	town.look()
	town.wantKept(1)
	town.wantHome(laptopID)
}

func (t *town) wantKept(want int) {
	t.t.Helper()
	var kept int
	if err := t.pool.QueryRow(t.t.Context(), "SELECT count(*) FROM places").Scan(&kept); err != nil || kept != want {
		t.t.Fatalf("%d places are kept, want %d, %v", kept, want, err)
	}
}

func TestANewRouterAtHomeIsHomeAtOnce(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	before := town.atHome()
	town.say(before, map[string]any{"home": "yes"})
	town.put(laptopAddress, firstPublic, "192.168.30.20")
	town.put(phoneAddress, firstPublic, "192.168.30.23")
	town.look()
	if after := town.wantTogether(laptopID, phoneID); after == before {
		t.Fatal("other addresses are the same place")
	}
	town.wantHome(laptopID, phoneID)
}

func TestARemovedDeviceIsForgottenAtAPlace(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	town.peers = []*ipnstate.PeerStatus{}
	town.look()
	var addresses int
	if err := town.pool.QueryRow(t.Context(), "SELECT count(*) FROM place_addresses").Scan(&addresses); err != nil || addresses != 1 {
		t.Fatalf("%d addresses are remembered, want the one of the computer, %v", addresses, err)
	}
}

func TestOnlyTheOwnerChangesAPlace(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	home := town.atHome()
	for name, test := range map[string]struct {
		caller identity.Caller
		place  string
		change map[string]any
		want   int
	}{
		"another login":    {identity.Caller{Login: otherLogin, DeviceID: "n9"}, home, map[string]any{"home": "no"}, http.StatusNotFound},
		"a tagged machine": {identity.Caller{Login: "me@example.com", Tags: []string{"tag:server"}, DeviceID: serverID}, home, map[string]any{"home": "no"}, http.StatusNotFound},
		"an unknown place": {coretest.Caller, nowhereID, map[string]any{"home": "yes"}, http.StatusNotFound},
		"no place":         {coretest.Caller, "home", map[string]any{"home": "yes"}, http.StatusUnprocessableEntity},
		"another word":     {coretest.Caller, home, map[string]any{"home": "maybe"}, http.StatusUnprocessableEntity},
	} {
		response := coretest.Serve(t, town.service, test.caller).Patch("/places/"+test.place, test.change)
		if response.Code != test.want {
			t.Errorf("%s gets %d, want %d", name, response.Code, test.want)
		}
	}
	town.wantHome(phoneID)
	town.wantEvents()
}
