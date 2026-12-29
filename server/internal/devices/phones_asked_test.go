package devices

import (
	"slices"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"
)

func lostAt(peer *ipnstate.PeerStatus, at time.Time) *ipnstate.PeerStatus {
	peer.Online, peer.LastSeen = false, at
	return peer
}

func TestAPhoneThatStillAnswersIsOnlineWithoutTailscalesServer(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	lost := bench.clock.read()
	bench.Tailnet.Reachable = map[string]bool{phoneAddress: true}
	for range 3 {
		bench.sync(lostAt(phone(), lost), server())
	}
	if device := bench.device(phoneID); !device.Online || device.LostLine || device.Connection == nil {
		t.Fatalf("a phone that answers = %+v", device)
	}
	if pinged := bench.Tailnet.TakePinged(); !slices.Equal(pinged, []string{phoneAddress}) {
		t.Fatalf("the hub asked %v", pinged)
	}
	bench.wantAlerts()
	bench.wantEvents()

	bench.clock.advance(lostLineAfter)
	bench.sync(lostAt(phone(), lost), server())
	bench.wantEvents(updated(phoneID))
	if device := bench.device(phoneID); !device.Online || !device.LostLine {
		t.Fatalf("a phone that Tailscale has not seen for minutes = %+v", device)
	}

	bench.Tailnet.Reachable = nil
	bench.clock.advance(askPhoneAgain)
	bench.sync(lostAt(phone(), lost), server())
	if device := bench.device(phoneID); device.Online || device.LostLine {
		t.Fatalf("a phone that no longer answers = %+v", device)
	}
	bench.Tailnet.TakePinged()
	bench.sync(phone(), server())
	if device := bench.device(phoneID); !device.Online || device.LostLine || len(bench.Tailnet.TakePinged()) > 0 {
		t.Fatalf("a phone that Tailscale sees again = %+v", device)
	}
}

func TestOnlyPhonesOfTheOwnerThatWereThereTodayAreAsked(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	now := bench.clock.read()
	yesterday := now.Add(-askPhoneFor - time.Minute)
	bench.sync(lostAt(phone(), yesterday), lostAt(server(), now))
	bench.sync(lostAt(ofOther(phone()), now), server())
	expired := lostAt(phone(), now)
	expired.Expired = true
	bench.sync(expired, server())
	if pinged := bench.Tailnet.TakePinged(); len(pinged) > 0 {
		t.Fatalf("the hub asked %v", pinged)
	}
}

func TestWhereAPhoneIsStaysUnknownWhileOnlyTheHubReachesIt(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.atHome()
	town.wantState(stateHome)
	town.turnOff(phoneID)
	lost := town.clock.read()
	town.Tailnet.Reachable = map[string]bool{phoneAddress: true}
	town.lookFor(lostLineAfter + 2*placeInterval)
	town.wantState(stateHome)
	if device := town.device(phoneID); !device.Online || device.Place == nil || device.Place.SeenAt.After(lost) {
		t.Fatalf("a phone that nobody can locate = %+v at %+v", device, device.Place)
	}
	town.events.take()
	town.look()
	town.wantEvents()
	town.lookFor(unknownAfter)
	town.wantState(stateUnknown)
	town.turnOn(phoneID)
	town.look()
	town.wantState(stateHome)
}
