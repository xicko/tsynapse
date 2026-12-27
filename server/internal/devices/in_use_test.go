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
	if isListed := slices.Contains(b.service.InUse(), id); isListed != (since != nil) {
		b.t.Fatalf("among the devices in use = %v", isListed)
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
	bench.service.uses.note(phoneID, true, bench.clock.read())
	if got := bench.device(phoneID); got.InUseSince == nil {
		t.Fatal("nobody uses the phone")
	}
	bench.sync(laptop(), offline(phone()))
	if got := bench.device(phoneID); got.InUseSince != nil {
		t.Fatalf("it is off and in use since %v", got.InUseSince)
	}
}
