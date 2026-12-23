package devices

import (
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type neighbours struct {
	*bench
	asked []string
	times map[string]time.Time
}

func newNeighbours(t *testing.T, found func(nodeID string) *nodelink.WakeCard) *neighbours {
	t.Helper()
	street := &neighbours{bench: newBench(t, phone(), server()), times: map[string]time.Time{}}
	street.Nodes.Capable = map[nodelink.Capability][]string{
		nodelink.CapabilityWake:     {"stranger", laptopID, serverID},
		nodelink.CapabilityTerminal: {serverID, laptopID},
	}
	street.Nodes.Handlers[nodelink.MethodWakeNeighbour] = func(nodeID string, parameters any) (any, error) {
		street.asked = append(street.asked, nodeID+" "+parameters.(nodelink.WakeLook).Address.String())
		return nodelink.WakeFound{Card: found(nodeID)}, nil
	}
	return street
}

func (n *neighbours) ask(want ...string) {
	n.t.Helper()
	n.asked = nil
	if err := n.service.askNeighbours(n.t.Context(), n.times); err != nil {
		n.t.Fatal(err)
	}
	if !slices.Equal(n.asked, want) {
		n.t.Fatalf("asked = %q, want %q", n.asked, want)
	}
}

func seen(ending string) *nodelink.WakeCard {
	card := cardOf(ending, "", nodelink.MediumUnknown)
	card.Address = netip.MustParsePrefix("192.0.2.40/24")
	return &card
}

func TestATrustedNeighbourFindsTheCard(t *testing.T) {
	t.Parallel()
	street := newNeighbours(t, func(string) *nodelink.WakeCard { return seen("09") })
	if err := street.reportCards(laptopID, cardOf("01", "Ethernet", nodelink.MediumWired)); err != nil {
		t.Fatal(err)
	}
	street.events.take()
	street.ask(laptopID + " 100.64.0.3")
	street.wantCards(serverID, "09  unknown neighbour")
	street.wantEvents(updated(serverID))

	street.clock.advance(neighbourRest)
	street.ask()
	street.clock.advance(neighbourLasts)
	street.ask(laptopID + " 100.64.0.3")
	street.wantEvents()
}

func TestTheComputerItselfKnowsBetter(t *testing.T) {
	t.Parallel()
	street := newNeighbours(t, func(string) *nodelink.WakeCard { return seen("09") })
	street.change(laptopID, map[string]any{"macAddress": "00:00:5e:00:53:01"})
	street.ask(laptopID + " 100.64.0.3")
	street.serverReports(cardOf("02", "Ethernet", nodelink.MediumWired))
	street.wantCards(serverID, "02 Ethernet wired computer")
	street.clock.advance(2 * neighbourLasts)
	street.ask()

	late := usableCards([]nodelink.WakeCard{*seen("09")}, foundByNeighbour)
	if err := street.service.keepCards(t.Context(), serverID, late); err != nil {
		t.Fatal(err)
	}
	street.wantCards(serverID, "02 Ethernet wired computer")
}

func TestANeighbourIsNotBelievedAboutACardOfAnotherComputer(t *testing.T) {
	t.Parallel()
	street := newNeighbours(t, func(string) *nodelink.WakeCard { return seen("01") })
	if err := street.reportCards(laptopID, cardOf("01", "Ethernet", nodelink.MediumWired)); err != nil {
		t.Fatal(err)
	}
	street.ask(laptopID + " 100.64.0.3")
	street.wantCards(serverID)
	street.ask()
}

func TestATypedAddressNeedsNoNeighbour(t *testing.T) {
	t.Parallel()
	street := newNeighbours(t, func(string) *nodelink.WakeCard { return nil })
	street.change(serverID, map[string]any{"macAddress": serverMAC})
	street.change(laptopID, map[string]any{"macAddress": "00:00:5e:00:53:02"})
	street.ask()
}

func TestAStrangerIsNotAsked(t *testing.T) {
	t.Parallel()
	street := newNeighbours(t, func(string) *nodelink.WakeCard { return seen("09") })
	street.Nodes.Capable[nodelink.CapabilityTerminal] = nil
	street.ask()
	street.wantCards(serverID)
}
