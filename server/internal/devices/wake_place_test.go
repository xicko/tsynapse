package devices

import (
	"net/http"
	"net/netip"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func newSleepingTown(t *testing.T, laptopPublic string) *town {
	t.Helper()
	town := newTown(t, phone(), offline(server()))
	town.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID, phoneID}}
	town.put(laptopAddress, laptopPublic, "192.168.7.20")
	town.put(phoneAddress, secondPublic, "192.168.7.23")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.look()
	town.change(serverID, map[string]any{"macAddress": serverMAC})
	return town
}

func (t *town) wantHelp(chance WakeUp, helpers ...string) {
	t.t.Helper()
	found := t.device(serverID)
	if found.WakeHelp == nil || found.WakeHelp.Chance != chance || !slices.Equal(found.WakeHelp.Helpers, helpers) {
		t.t.Fatalf("help = %+v, want %s through %q", found.WakeHelp, chance, helpers)
	}
	if found.Power != nil && found.Power.WakeUp != chance {
		t.t.Fatalf("wakeUp = %s, want %s", found.Power.WakeUp, chance)
	}
}

func nodesOf(asked []askedNode) []string {
	var nodeIDs []string
	for _, call := range asked {
		nodeIDs = append(nodeIDs, call.nodeID)
	}
	slices.Sort(nodeIDs)
	return nodeIDs
}

func TestAComputerAtTheSamePlaceWakes(t *testing.T) {
	t.Parallel()
	home := nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.168.7.0/24"), Router: homeRouter}
	docker := nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("172.17.0.0/16")}
	for name, reported := range map[string][]nodelink.WakeNetwork{"it reports its networks": {docker, home}, "an old node": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			town := newSleepingTown(t, firstPublic)
			if reported != nil {
				town.reportNetworks(laptopID, reported...)
			}
			town.wantHelp(wakeUpLikely, laptopID)
			asked := town.recordNetworks(nil)
			town.wake(http.StatusAccepted)
			if got := nodesOf(*asked); !slices.Equal(got, []string{laptopID}) {
				t.Fatalf("asked %+v, want only the laptop", *asked)
			}
			if reported != nil && !slices.Equal((*asked)[0].networks, []nodelink.WakeNetwork{home}) {
				t.Fatalf("asked for %+v, want only the network at home", (*asked)[0].networks)
			}
		})
	}
}

func TestEveryoneWakesWhenNobodyIsAtTheSamePlace(t *testing.T) {
	t.Parallel()
	town := newSleepingTown(t, secondPublic)
	town.reportNetworks(phoneID, nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.168.7.0/24"), Router: homeRouter})
	town.wantHelp(wakeUpUnsure, laptopID, phoneID)
	asked := town.recordNetworks(nil)
	town.wake(http.StatusAccepted)
	if got := nodesOf(*asked); !slices.Equal(got, []string{laptopID, phoneID}) {
		t.Fatalf("asked %+v, want everyone", *asked)
	}
}

func TestTheOthersWakeWhenTheOneAtTheSamePlaceCannot(t *testing.T) {
	t.Parallel()
	town := newSleepingTown(t, firstPublic)
	town.reportNetworks(laptopID, nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.168.7.0/24"), Router: homeRouter})
	asked := town.recordNetworks(map[string]any{laptopID: nodelink.WakeSent{Absent: true}})
	town.wake(http.StatusAccepted)
	if got := nodesOf(*asked); !slices.Contains(got, phoneID) {
		t.Fatalf("asked %+v, want also the phone", *asked)
	}
}

func TestAnotherRouterSpeaksAgainstThePlace(t *testing.T) {
	t.Parallel()
	town := newSleepingTown(t, firstPublic)
	if err := town.reportCards(serverID, cardAt("01", "192.168.7.40/24", homeRouter)); err != nil {
		t.Fatal(err)
	}
	town.reportNetworks(laptopID, nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.168.7.0/24"), Router: "00:00:5e:00:53:fe"})
	town.wantHelp(wakeUpUnsure, laptopID, phoneID)
}

func TestAComputerThatMovesChangesWhoCanWake(t *testing.T) {
	t.Parallel()
	town := newSleepingTown(t, secondPublic)
	home := nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.168.7.0/24"), Router: homeRouter}
	town.events.take()
	town.reportNetworks(laptopID, home)
	town.wantEvents(synced())
	town.reportNetworks(laptopID, home)
	town.wantEvents()
}

func TestWhyNobodyCanWake(t *testing.T) {
	t.Parallel()
	town := newSleepingTown(t, firstPublic)
	town.Nodes.Capable = nil
	town.wantHelp(wakeUpNoNode)
	town.change(serverID, map[string]any{"macAddress": ""})
	town.wantHelp(wakeUpNoCard)
	town.Settings.Values.WakeEnabled = false
	town.wantHelp(wakeUpTurnedOff)
	if help := town.device(phoneID).WakeHelp; help != nil {
		t.Fatalf("a phone has the help %+v", *help)
	}
}
