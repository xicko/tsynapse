package devices

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const onTheRoad = "10.45.3.2"

func (t *town) presence() Presence {
	t.t.Helper()
	response := t.api.Get("/presence")
	coretest.WantStatus(t.t, response.Code, http.StatusOK)
	return coretest.Decode[Presence](t.t, response.Body.Bytes())
}

func (t *town) wantState(want HomeState) Presence {
	t.t.Helper()
	got := t.presence()
	if got.State != want {
		t.t.Fatalf("presence = %+v, want %s", got, want)
	}
	return got
}

func (t *town) lookFor(duration time.Duration) {
	t.t.Helper()
	until := t.clock.read().Add(duration)
	for t.clock.read().Before(until) {
		t.look()
	}
}

func (t *town) leaveHome() {
	t.put(phoneAddress, secondPublic, onTheRoad)
}

func (t *town) comeHome() {
	t.put(phoneAddress, firstPublic, "192.168.7.23")
}

func (t *town) carry(deviceID string) {
	t.t.Helper()
	response := t.api.Patch("/presence", map[string]any{"deviceId": deviceID})
	coretest.WantStatus(t.t, response.Code, http.StatusNoContent)
	t.wantEvents(published{kind: events.PresenceUpdated})
}

func TestTheOwnerLeavesAndComesHome(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	if got := town.wantState(stateHome); got.DeviceID != phoneID || got.DeviceChosen {
		t.Fatalf("presence = %+v", got)
	}
	if carried, err := town.service.CarriedPhone(t.Context()); err != nil || carried != phoneID {
		t.Fatalf("the carried phone is %q, %v", carried, err)
	}

	town.leaveHome()
	town.look()
	left := town.clock.read()
	town.look()
	town.wantState(stateHome)
	town.events.take()
	town.lookFor(awayAfter)
	if got := town.wantState(stateAway); got.Since == nil || got.Since.After(left) {
		t.Fatalf("away since %v, want before %s", got.Since, left)
	}
	town.wantEvents(published{kind: events.PresenceUpdated})

	town.start()
	town.look()
	town.wantState(stateAway)
	town.comeHome()
	town.look()
	town.wantState(stateHome)
}

func TestAShortLossOfTheWiFiIsNoLeaving(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	since := town.wantState(stateHome).Since
	for range 4 {
		town.leaveHome()
		town.look()
		town.comeHome()
		town.look()
	}
	if got := town.wantState(stateHome); !got.Since.Equal(*since) {
		t.Fatalf("home since %s, want %s", got.Since, since)
	}
}

func TestASilentPhoneIsUnknownAfterAWhile(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	town.turnOff(phoneID)
	silent := town.clock.read()
	town.lookFor(unknownAfter - 5*time.Minute)
	town.wantState(stateHome)
	town.lookFor(10 * time.Minute)
	if got := town.wantState(stateUnknown); got.DeviceID != phoneID || !got.Since.Equal(silent) {
		t.Fatalf("presence = %+v, want unknown since %s", got, silent)
	}
	town.turnOn(phoneID)
	town.look()
	town.wantState(stateHome)
}

func TestAnOutageAtHomeIsNoLeaving(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), server(), tv())
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.put(tvAddress, firstPublic, "192.168.7.50")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	town.wantHome(phoneID, serverID, tvID)

	town.turnOff(serverID, tvID)
	town.leaveHome()
	town.lookFor(2 * awayAfter)
	town.wantState(stateUnknown)

	town.turnOn(serverID, tvID)
	town.look()
	town.wantState(stateUnknown)
	town.comeHome()
	town.look()
	town.wantState(stateHome)

	town.turnOff(tvID)
	town.leaveHome()
	town.lookFor(2 * awayAfter)
	town.wantState(stateAway)
}

func TestAVPNOnTheComputerDoesNotSendTheOwnerAway(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	home := town.atHome()
	town.put(laptopAddress, "203.0.113.200", "192.168.7.20")
	town.lookFor(4 * placeDispute)
	if town.placeOf(phoneID).ID == home && town.placeOf(laptopID).ID == home {
		t.Fatal("both devices are still at one place, so this test shows nothing")
	}
	if got := town.presence(); got.State == stateAway {
		t.Fatalf("presence = %+v, the phone still has its address of home", got)
	}
	town.put(phoneAddress, firstPublic, "192.168.7.99")
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.look()
	town.wantState(stateHome)
}

func TestThePhoneThatGoesOutIsTheOneThatIsCarried(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), tablet())
	town.put(tabletAddress, firstPublic, "192.168.7.24")
	town.atHome()
	if got := town.wantState(stateUnknown); got.DeviceID != "" || got.Since != nil {
		t.Fatalf("presence = %+v, but no phone ever left", got)
	}
	town.leaveHome()
	town.lookFor(2 * awayAfter)
	if got := town.wantState(stateAway); got.DeviceID != phoneID {
		t.Fatalf("presence = %+v, want the phone", got)
	}
	town.events.take()

	town.carry(tabletID)
	if got := town.wantState(stateHome); got.DeviceID != tabletID || !got.DeviceChosen {
		t.Fatalf("presence = %+v, want the tablet", got)
	}
	town.comeHome()
	town.start()
	town.look()
	town.events.take()
	if got := town.presence(); got.DeviceID != tabletID {
		t.Fatalf("presence = %+v, want what the owner chose", got)
	}
	town.carry("")
	town.leaveHome()
	town.lookFor(2 * awayAfter)
	if got := town.wantState(stateAway); got.DeviceID != phoneID || got.DeviceChosen {
		t.Fatalf("presence = %+v, want the phone again", got)
	}
}

func TestAHubThatHearsNothingDoesNotKnow(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	town.clock.advance(unknownAfter + time.Minute)
	town.wantState(stateUnknown)
	town.look()
	town.wantState(stateHome)
}

func TestOnlyTheOwnerKnowsWhoIsAtHome(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	for name, caller := range map[string]identity.Caller{
		"another login":    {Login: otherLogin, DeviceID: "n9"},
		"a tagged machine": {Login: "me@example.com", Tags: []string{"tag:server"}, DeviceID: serverID},
	} {
		api := coretest.Serve(t, town.service, caller)
		response := api.Get("/presence")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		if got := coretest.Decode[Presence](t, response.Body.Bytes()); got != (Presence{State: stateUnknown}) {
			t.Errorf("%s reads %+v", name, got)
		}
		if response := api.Patch("/presence", map[string]any{"deviceId": phoneID}); response.Code != http.StatusNotFound {
			t.Errorf("%s changes the phone and gets %d", name, response.Code)
		}
		coretest.WantStatus(t, api.Patch("/presence", map[string]any{"deviceId": ""}).Code, http.StatusNoContent)
	}
	coretest.WantStatus(t, town.api.Patch("/presence", map[string]any{"deviceId": laptopID}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, town.api.Patch("/presence", map[string]any{"deviceId": "n99"}).Code, http.StatusNotFound)
	town.wantEvents()

	if _, err := town.pool.Exec(t.Context(), "UPDATE devices SET owner_login = $1 WHERE id = $2", otherLogin, phoneID); err != nil {
		t.Fatal(err)
	}
	api := coretest.Serve(t, town.service, identity.Caller{Login: otherLogin, DeviceID: phoneID})
	if response := api.Patch("/presence", map[string]any{"deviceId": phoneID}); response.Code != http.StatusNotFound {
		t.Errorf("another login puts its phone in the place of the owner's and gets %d", response.Code)
	}
}
