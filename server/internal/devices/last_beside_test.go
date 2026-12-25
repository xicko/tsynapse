package devices

import (
	"net/http"
	"net/netip"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func newLonelyTown(t *testing.T) *town {
	t.Helper()
	town := newTown(t, offline(server()), phone(), tv())
	town.look()
	town.mustReport(serverID, cardAt("01", "192.168.7.40/24", homeRouter))
	return town
}

func (t *town) mustReport(deviceID string, cards ...nodelink.WakeCard) {
	t.t.Helper()
	if err := t.reportCards(deviceID, cards...); err != nil {
		t.t.Fatal(err)
	}
}

func (t *town) wantLastBeside(chance WakeUp, deviceID string, seenAt time.Time, stillThere bool) {
	t.t.Helper()
	help := t.device(serverID).WakeHelp
	if help == nil || help.Chance != chance || help.LastBeside == nil {
		t.t.Fatalf("help = %+v, want %s and %s", help, chance, deviceID)
	}
	last := *help.LastBeside
	if last.DeviceID != deviceID || !last.SeenAt.Equal(seenAt) || last.StillThere != stillThere {
		t.t.Fatalf("last beside = %+v, want %s at %s, still there: %t", last, deviceID, seenAt, stillThere)
	}
	for _, listed := range coretest.Decode[DeviceList](t.t, t.api.Get("/devices").Body.Bytes()).Items {
		if listed.ID == serverID && (listed.WakeHelp.LastBeside == nil || listed.WakeHelp.LastBeside.DeviceID != deviceID) {
			t.t.Fatalf("the list says %+v", listed.WakeHelp)
		}
	}
}

func (t *town) wantNobodyBeside(chance WakeUp) {
	t.t.Helper()
	if help := t.device(serverID).WakeHelp; help == nil || help.Chance != chance || help.LastBeside != nil {
		t.t.Fatalf("help = %+v, want %s and nobody beside", help, chance)
	}
}

func TestTheLastComputerOnTheSameNetworkIsNamed(t *testing.T) {
	t.Parallel()
	town := newLonelyTown(t)
	town.wantNobodyBeside(wakeUpNoNode)
	town.mustReport(tvID, cardAt("03", "192.168.7.50/24", homeRouter))
	town.look()
	left := *town.device(tvID).LastSeenAt
	town.turnOff(tvID)
	town.look()
	town.clock.advance(2 * time.Hour)
	town.wantLastBeside(wakeUpNoNode, tvID, *town.device(tvID).LastSeenAt, false)
	if seen := *town.device(tvID).LastSeenAt; seen.Before(left) {
		t.Fatalf("seen at %s, before it was %s", seen, left)
	}

	town.mustReport(laptopID, cardAt("02", "192.168.7.20/24", homeRouter))
	town.wantLastBeside(wakeUpNoNode, laptopID, town.clock.read(), true)
}

func TestAComputerThatMovedWasThereWhenItsCardSaidSo(t *testing.T) {
	t.Parallel()
	town := newLonelyTown(t)
	town.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID}}
	left := town.clock.read()
	town.mustReport(laptopID, cardAt("02", "192.168.7.20/24", homeRouter))
	town.clock.advance(3 * time.Hour)
	town.mustReport(laptopID, cardAt("12", "192.168.9.20/24", "00:00:5e:00:53:f9"))
	town.look()
	town.wantLastBeside(wakeUpUnsure, laptopID, left, false)
}

func TestAComputerThatIsOnWithoutANodeIsStillThere(t *testing.T) {
	t.Parallel()
	town := newLonelyTown(t)
	town.mustReport(laptopID, cardAt("02", "192.168.7.20/24", homeRouter))
	town.look()
	seen := town.device(laptopID).LastSeenAt
	town.wantLastBeside(wakeUpNoNode, laptopID, *seen, true)
}

func TestAPlaceSaysWhoWasBeside(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone(), tv())
	town.put(tvAddress, firstPublic, "192.168.7.50")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.sync(town.peers...)
	town.mustReport(tvID, cardAt("03", "192.168.7.50/24", ""))
	town.look()
	town.change(serverID, map[string]any{"macAddress": serverMAC})
	town.turnOff(serverID, tvID, phoneID)
	town.look()
	town.clock.advance(time.Hour)
	town.wantLastBeside(wakeUpNoNode, tvID, *town.device(tvID).LastSeenAt, false)

	town.mustReport(serverID, cardAt("01", "192.168.7.40/24", homeRouter))
	town.mustReport(tvID, cardAt("03", "192.168.7.50/24", "00:00:5e:00:53:fe"))
	town.wantNobodyBeside(wakeUpNoNode)
}

func TestNobodyIsNamedWhereItDoesNotHelp(t *testing.T) {
	t.Parallel()
	town := newLonelyTown(t)
	town.mustReport(phoneID, cardAt("04", "192.168.7.23/24", homeRouter))
	town.wantNobodyBeside(wakeUpNoNode)
	town.mustReport(laptopID, cardAt("02", "192.168.7.20/24", homeRouter))
	town.Settings.Values.WakeEnabled = false
	town.wantNobodyBeside(wakeUpTurnedOff)
	town.Settings.Values.WakeEnabled = true
	town.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID}}
	town.reportNetworks(laptopID, nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.168.7.0/24"), Router: homeRouter})
	town.wantNobodyBeside(wakeUpLikely)
}

func TestOnlyTheOwnerReadsWhoWasBeside(t *testing.T) {
	t.Parallel()
	town := newLonelyTown(t)
	town.mustReport(laptopID, cardAt("02", "192.168.7.20/24", homeRouter))
	api := coretest.Serve(t, town.service, identity.Caller{Login: "friend@example.com", DeviceID: "n9"})
	response := api.Get("/devices/" + serverID)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if help := coretest.Decode[Device](t, response.Body.Bytes()).WakeHelp; help == nil || help.LastBeside != nil {
		t.Fatalf("a stranger reads %+v", help)
	}
}
