package devices

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (b *bench) say(inUse bool) {
	b.t.Helper()
	response := b.api.Put("/devices/"+coretest.Caller.DeviceID+"/activity", map[string]any{"inUse": inUse})
	coretest.WantStatus(b.t, response.Code, http.StatusNoContent)
}

func (b *bench) wantUse(since *time.Time) {
	b.t.Helper()
	id := coretest.Caller.DeviceID
	got := b.device(id).InUseSince
	if (got == nil) != (since == nil) || got != nil && !got.Equal(*since) {
		b.t.Fatalf("in use since %v, want %v", got, since)
	}
	if isListed := slices.Contains(b.service.QuietingPhones(), id); isListed != (since != nil) {
		b.t.Fatalf("among the devices that quiet the phones = %v", isListed)
	}
}

func TestAComputerSaysWhenItIsUsed(t *testing.T) {
	t.Parallel()
	bench := newBench(t, laptop(), phone())
	bench.wantUse(nil)

	began := bench.clock.read()
	bench.say(true)
	bench.wantEvents(updated(laptopID))
	bench.wantUse(&began)

	bench.clock.advance(inUseFor - time.Second)
	bench.say(true)
	bench.clock.advance(inUseFor - time.Second)
	bench.wantEvents()
	bench.wantUse(&began)

	bench.say(false)
	bench.wantEvents(updated(laptopID))
	bench.wantUse(nil)
	bench.say(false)
	bench.wantEvents()

	coretest.WantStatus(t, bench.api.Put("/devices/"+phoneID+"/activity", map[string]any{"inUse": true}).Code, http.StatusForbidden)
}

func TestAComputerThatGoesSilentIsNotInUse(t *testing.T) {
	t.Parallel()
	bench := newBench(t, laptop())
	bench.say(true)
	bench.events.take()

	bench.service.endSilentUses()
	bench.wantEvents()
	bench.clock.advance(inUseFor)
	bench.wantUse(nil)
	bench.service.endSilentUses()
	bench.wantEvents(updated(laptopID))
	bench.service.endSilentUses()
	bench.wantEvents()

	again := bench.clock.read()
	bench.say(true)
	bench.wantEvents(updated(laptopID))
	bench.wantUse(&again)
}

func TestOnlyItsOwnerSeesThatADeviceIsInUse(t *testing.T) {
	t.Parallel()
	bench := newBench(t, laptop(), phone())
	bench.say(true)
	for name, caller := range map[string]identity.Caller{
		"somebody else": {Login: "you@example.com", DeviceID: phoneID},
		"a server":      {Login: "me@example.com", DeviceID: serverID, Tags: []string{"tag:server"}},
	} {
		api := coretest.Serve(t, bench.service, caller)
		response := api.Get("/devices/" + laptopID)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		if got := coretest.Decode[Device](t, response.Body.Bytes()); got.InUseSince != nil {
			t.Errorf("%s reads that it is in use since %v", name, got.InUseSince)
		}
	}
}

func TestADeviceThatIsOffIsNotInUse(t *testing.T) {
	t.Parallel()
	bench := newBench(t, laptop(), phone())
	bench.service.uses.begin(phoneID, inUseFor, true, bench.clock.read())
	if got := bench.device(phoneID); got.InUseSince == nil {
		t.Fatal("nobody uses the phone")
	}
	bench.sync(laptop(), offline(phone()))
	if got := bench.device(phoneID); got.InUseSince != nil {
		t.Fatalf("it is off and in use since %v", got.InUseSince)
	}
}

func (b *bench) phoneSays(body map[string]any) {
	b.t.Helper()
	api := coretest.Serve(b.t, b.service, identity.Caller{Login: "me@example.com", DeviceID: phoneID})
	coretest.WantStatus(b.t, api.Put("/devices/"+phoneID+"/activity", body).Code, http.StatusNoContent)
}

func TestAPhoneInUseHoldsLongerAndLetsPhonesRing(t *testing.T) {
	t.Parallel()
	bench := newBench(t, laptop(), phone())
	bench.phoneSays(map[string]any{"inUse": true, "seconds": 600, "phonesRing": true})
	if quieting := bench.service.QuietingPhones(); len(quieting) != 0 {
		t.Fatalf("%q quiet the phones", quieting)
	}
	if inUse := bench.service.PhonesInUse(); !slices.Equal(inUse, []string{phoneID}) {
		t.Fatalf("phones in use = %q", inUse)
	}
	bench.clock.advance(10*time.Minute - time.Second)
	if bench.device(phoneID).InUseSince == nil {
		t.Fatal("the phone is forgotten too early")
	}
	bench.clock.advance(time.Second)
	if since := bench.device(phoneID).InUseSince; since != nil {
		t.Fatalf("the phone is silent and in use since %v", since)
	}
}

func TestAPhoneThatIsControlledIsNotInUse(t *testing.T) {
	t.Parallel()
	bench := newBench(t, laptop(), phone())
	inUse := map[string]any{"inUse": true, "seconds": 600, "phonesRing": true}
	wantUsed := func(when string, want bool) {
		t.Helper()
		if since := bench.device(phoneID).InUseSince; (since != nil) != want {
			t.Fatalf("%s: in use since %v", when, since)
		}
	}
	bench.phoneSays(inUse)
	bench.events.take()
	screen := bench.service.Control(phoneID)
	if !bench.service.IsControlled(phoneID) {
		t.Error("nobody knows that the phone is controlled")
	}
	bench.wantEvents(updated(phoneID))
	wantUsed("somebody else took it", false)

	bench.service.Control(phoneID)()
	bench.clock.advance(afterControlled)
	bench.service.endSilentUses()
	bench.phoneSays(inUse)
	wantUsed("its screen is open elsewhere", false)

	screen()
	screen()
	bench.phoneSays(inUse)
	wantUsed("its screen was closed just now", false)
	bench.clock.advance(afterControlled)
	bench.service.endSilentUses()
	bench.phoneSays(inUse)
	wantUsed("nobody controls it any more", true)
}
