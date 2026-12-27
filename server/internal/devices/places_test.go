package devices

import (
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	laptopAddress = "100.64.0.1"
	phoneAddress  = "100.64.0.2"
	tabletID      = "n4"
	tabletAddress = "100.64.0.4"
	tvID          = "n5"
	tvAddress     = "100.64.0.5"

	firstPublic  = "198.51.100.7"
	secondPublic = "203.0.113.9"
)

type town struct {
	*bench
	peers []*ipnstate.PeerStatus
}

func newTown(t *testing.T, peers ...*ipnstate.PeerStatus) *town {
	t.Helper()
	found := &town{bench: newBench(t), peers: peers}
	found.Tailnet.Endpoints = map[string][]string{}
	return found
}

func tablet() *ipnstate.PeerStatus {
	return peerOf(tabletID, "tablet", "iOS", tabletAddress)
}

func tv() *ipnstate.PeerStatus {
	return peerOf(tvID, "tv", "linux", tvAddress)
}

func (t *town) put(device string, addresses ...string) {
	var endpoints []string
	for index, address := range addresses {
		port := uint16(41641 + index)
		endpoints = append(endpoints, netip.AddrPortFrom(netip.MustParseAddr(address), port).String())
	}
	t.Tailnet.Endpoints[device] = endpoints
}

func (t *town) turnOff(ids ...string) {
	for _, peer := range t.peers {
		if peer.Online && slices.Contains(ids, string(peer.ID)) {
			peer.Online, peer.LastSeen = false, t.clock.read()
		}
	}
}

func (t *town) turnOn(ids ...string) {
	for _, peer := range t.peers {
		peer.Online = peer.Online || slices.Contains(ids, string(peer.ID))
	}
}

func (t *town) look() {
	t.t.Helper()
	t.clock.advance(placeInterval)
	t.sync(t.peers...)
	if err := t.service.locate(t.t.Context()); err != nil {
		t.t.Fatal(err)
	}
}

func (t *town) placeOf(deviceID string) Place {
	t.t.Helper()
	place := t.device(deviceID).Place
	if place == nil {
		t.t.Fatalf("%s has no place", deviceID)
	}
	return *place
}

func (t *town) wantTogether(deviceIDs ...string) string {
	t.t.Helper()
	first := t.placeOf(deviceIDs[0]).ID
	for _, deviceID := range deviceIDs[1:] {
		if place := t.placeOf(deviceID); place.ID != first {
			t.t.Fatalf("%s is not where %s is", deviceID, deviceIDs[0])
		}
	}
	return first
}

func (t *town) wantApart(first, second string) {
	t.t.Helper()
	if t.placeOf(first).ID == t.placeOf(second).ID {
		t.t.Fatalf("%s and %s are at one place", first, second)
	}
}

func (t *town) wantNowhere(deviceIDs ...string) {
	t.t.Helper()
	for _, deviceID := range deviceIDs {
		if place := t.device(deviceID).Place; place != nil {
			t.t.Fatalf("%s is at %+v, want nowhere", deviceID, *place)
		}
	}
}

func (t *town) wantAddress(deviceID, address string) {
	t.t.Helper()
	if got := t.placeOf(deviceID).Address; got != address {
		t.t.Fatalf("the address of %s is %s, want %s", deviceID, got, address)
	}
}

func TestTheHubDoesNotKeepWhereDevicesOfOtherPeopleAre(t *testing.T) {
	t.Parallel()
	guest := tv()
	town := newTown(t, phone(), guest)
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.put(tvAddress, firstPublic, "192.168.7.50")
	town.look()
	home := town.wantTogether(laptopID, phoneID, tvID)
	coretest.WantStatus(t, town.api.Patch("/places/"+home, map[string]any{"name": "Home"}).Code, http.StatusNoContent)
	town.look()
	ofOther(guest)
	town.look()
	town.look()
	town.wantTogether(laptopID, phoneID)
	town.wantNowhere(tvID)
	town.wantAt("192.168.7.50", laptopID, "")
	for _, table := range []string{"device_places", "place_addresses"} {
		var kept int
		if err := town.pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table+" WHERE device_id = $1", tvID).Scan(&kept); err != nil || kept != 0 {
			t.Errorf("%s keeps %d rows of it, %v", table, kept, err)
		}
	}
}

func cardAt(ending, address, router string) nodelink.WakeCard {
	card := cardOf(ending, "Ethernet", nodelink.MediumWired)
	card.Address, card.Router = netip.MustParsePrefix(address), router
	return card
}

func TestDevicesOnOneNetworkAreAtOnePlace(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), server(), tv())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.put(serverAddress, secondPublic, "192.168.7.40")
	town.put(tvAddress, firstPublic, "192.168.2.20")
	town.look()
	town.wantTogether(laptopID, phoneID)
	town.wantApart(laptopID, serverID)
	town.wantApart(laptopID, tvID)
	town.wantAddress(phoneID, "192.168.7.23")
	town.wantEvents(synced(), synced(), published{kind: events.PresenceUpdated})

	place := town.placeOf(laptopID)
	town.look()
	town.wantEvents()
	if later := town.placeOf(laptopID); later.ID != place.ID || !later.SeenAt.After(place.SeenAt) {
		t.Fatalf("place = %+v, before it was %+v", later, place)
	}
	beside, err := town.service.Beside(t.Context(), phoneID)
	if err != nil || !slices.Equal(beside, []string{laptopID}) {
		t.Fatalf("beside the phone = %q, %v", beside, err)
	}
}

func TestVirtualNetworksAreNoPlace(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), server(), tablet(), tv())
	town.put(laptopAddress, firstPublic, "172.17.0.1", "172.18.0.1", "192.168.56.1", "10.211.55.2", "192.168.122.1", "172.26.240.1")
	town.put(tvAddress, firstPublic, "172.17.0.2", "172.18.0.4", "192.168.122.40", "10.0.2.15")
	town.put(serverAddress, secondPublic, "2001:db8:1::1")
	town.put(phoneAddress, firstPublic, "10.45.3.2", "100.72.1.9")
	town.put(tabletAddress, firstPublic, "10.45.3.9")
	town.look()
	town.wantNowhere(laptopID, tvID, serverID, phoneID, tabletID)
	town.wantEvents(synced())

	town.put(laptopAddress, firstPublic, "10.2.0.2", "172.17.0.1", "192.168.7.20")
	town.put(tvAddress, firstPublic, "10.2.0.2", "172.17.0.1", "192.168.7.30")
	town.put(phoneAddress, firstPublic, "10.45.3.2", "192.168.7.23")
	town.look()
	town.wantTogether(laptopID, tvID, phoneID)
	town.wantAddress(laptopID, "192.168.7.20")
	town.wantAddress(phoneID, "192.168.7.23")
	town.wantNowhere(tabletID)
}

func TestAPhoneInAHomeWithCarrierNumbers(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), tv())
	town.put(phoneAddress, firstPublic, "10.0.0.23")
	town.look()
	town.wantNowhere(phoneID)
	town.put(tvAddress, firstPublic, "10.0.0.5")
	town.look()
	town.wantTogether(phoneID, tvID)
}

func TestACardTellsTheRealNetworkFromAVPN(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone())
	town.put(laptopAddress, firstPublic, "10.8.0.6", "192.168.4.20")
	town.put(serverAddress, firstPublic, "10.8.0.10", "192.168.9.40")
	town.look()
	town.wantTogether(laptopID, serverID)

	for deviceID, card := range map[string]nodelink.WakeCard{
		laptopID: cardAt("01", "192.168.4.20/22", "00:00:5e:00:53:f1"),
		serverID: cardAt("02", "192.168.9.40/24", "00:00:5e:00:53:f2"),
	} {
		if err := town.reportCards(deviceID, card); err != nil {
			t.Fatal(err)
		}
	}
	town.put(phoneAddress, firstPublic, "192.168.5.77")
	for range int(placeDispute/placeInterval) + 2 {
		town.look()
	}
	town.wantApart(laptopID, serverID)
	town.wantAddress(laptopID, "192.168.4.20")
	town.wantTogether(laptopID, phoneID)
}

func TestADeviceThatIsOffKeepsItsLastPlace(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	town.events.take()
	left := town.clock.read()
	town.turnOff(serverID)
	town.look()
	town.wantEvents(updated(serverID))
	for range 3 {
		town.look()
	}
	town.wantEvents()
	town.wantTogether(laptopID, serverID)
	if got := town.placeOf(serverID); !got.SeenAt.Equal(left) || got.Address != "192.168.7.40" {
		t.Fatalf("place = %+v, want the one of %s", got, left)
	}

	town.put(serverAddress, firstPublic, "10.45.3.2")
	town.start()
	town.look()
	town.wantTogether(laptopID, serverID)

	town.clock.advance(placeMemory)
	town.look()
	town.wantNowhere(serverID)
	town.wantTogether(laptopID, phoneID)
}

func TestADeviceThatWasOffFromTheStartHasALastPlace(t *testing.T) {
	t.Parallel()
	away := offline(server())
	away.LastSeen = time.Date(2026, 5, 3, 20, 0, 0, 0, time.UTC)
	town := newTown(t, away)
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.look()
	town.wantTogether(laptopID, serverID)
	if got := town.placeOf(serverID); !got.SeenAt.Equal(away.LastSeen) {
		t.Fatalf("seen at %s, want %s", got.SeenAt, away.LastSeen)
	}
}

func TestAPlaceSurvivesANewPublicAddress(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone(), tv())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	before := town.wantTogether(laptopID, serverID, phoneID)
	town.turnOff(serverID)
	town.look()

	town.put(laptopAddress, secondPublic, "192.168.7.20")
	town.look()
	town.look()
	town.put(phoneAddress, secondPublic, "192.168.7.23")
	town.put(tvAddress, secondPublic, "192.168.7.50")
	town.look()
	town.start()
	town.look()
	if after := town.wantTogether(laptopID, serverID, phoneID, tvID); after != before {
		t.Fatalf("the place was %s and is %s now", before, after)
	}

	town.put(serverAddress, secondPublic, "192.168.7.41")
	town.turnOn(serverID)
	town.look()
	if after := town.wantTogether(laptopID, serverID); after != before {
		t.Fatalf("the place was %s and is %s now", before, after)
	}
}

func TestADeviceThatLeavesIsNoLongerThere(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	home := town.wantTogether(laptopID, serverID, phoneID)
	town.events.take()

	town.put(phoneAddress, secondPublic, "10.45.3.2")
	town.look()
	town.wantNowhere(phoneID)
	town.wantEvents(updated(phoneID))

	town.put(laptopAddress, secondPublic, "192.168.7.77")
	town.look()
	town.wantApart(laptopID, serverID)

	town.put(laptopAddress, secondPublic, "192.168.7.40")
	town.look()
	town.put(laptopAddress, firstPublic, "192.168.7.21")
	town.look()
	if back := town.wantTogether(laptopID, serverID); back != home {
		t.Fatalf("home was %s and is %s now", home, back)
	}
}

func TestTheSameNumbersElsewhereBecomeAPlaceOfTheirOwn(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	home := town.wantTogether(laptopID, serverID, phoneID)
	town.turnOff(phoneID)
	town.look()

	town.put(laptopAddress, secondPublic, "192.168.7.20")
	for range int(placeDispute/placeInterval) + 2 {
		town.look()
	}
	town.wantApart(laptopID, serverID)
	if stayed := town.wantTogether(serverID, phoneID); stayed != home {
		t.Fatalf("home was %s and is %s now", home, stayed)
	}
}

func TestTwoHomesBehindOneCarrierAreTwoPlaces(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone(), tablet(), tv())
	town.put(laptopAddress, firstPublic, "192.168.7.20", "2001:db8:a::20")
	town.put(phoneAddress, firstPublic, "192.168.7.23", "2001:db8:a::23")
	town.put(serverAddress, firstPublic, "192.168.7.40", "2001:db8:b::40")
	town.put(tvAddress, firstPublic, "192.168.7.50", "2001:db8:b::50")
	town.look()
	town.wantTogether(laptopID, phoneID)
	town.wantTogether(serverID, tvID)
	town.wantApart(laptopID, serverID)

	town.put(phoneAddress, firstPublic, "192.168.7.23", "2001:db8:c::23")
	town.put(tabletAddress, firstPublic, "192.168.7.24", "2001:db8:d::24")
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	for deviceID, card := range map[string]nodelink.WakeCard{
		laptopID: cardAt("01", "192.168.7.20/24", "00:00:5e:00:53:f1"),
		serverID: cardAt("02", "192.168.7.40/24", "00:00:5e:00:53:f2"),
	} {
		if err := town.reportCards(deviceID, card); err != nil {
			t.Fatal(err)
		}
	}
	town.look()
	town.wantApart(laptopID, serverID)
	town.wantApart(tabletID, laptopID)
	town.wantApart(tabletID, serverID)
}

func TestARouterOrAnIPv6NetworkIsProofWithoutAPublicAddress(t *testing.T) {
	t.Parallel()
	town := newTown(t, server(), phone(), tv())
	town.put(laptopAddress, firstPublic, "192.168.7.20", "2001:db8:a::20")
	town.put(phoneAddress, secondPublic, "192.168.7.23", "2001:db8:a::23", "2001:db8:c::1")
	town.put(serverAddress, "192.168.7.40")
	town.put(tvAddress, secondPublic, "192.168.7.50")
	town.sync(town.peers...)
	for deviceID, card := range map[string]nodelink.WakeCard{
		laptopID: cardAt("01", "192.168.7.20/24", "00:00:5e:00:53:f1"),
		serverID: cardAt("02", "192.168.7.40/24", "00:00:5e:00:53:f1"),
	} {
		if err := town.reportCards(deviceID, card); err != nil {
			t.Fatal(err)
		}
	}
	town.look()
	town.wantTogether(laptopID, phoneID, serverID)
}

func TestTailscaleIsAskedRarely(t *testing.T) {
	t.Parallel()
	town := newTown(t, offline(server()), phone())
	town.look()
	if asked := town.Tailnet.TakeAsked(); !slices.Equal(asked, []string{laptopAddress, phoneAddress, serverAddress}) {
		t.Fatalf("asked about %q", asked)
	}
	for range 4 {
		if err := town.service.locate(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if asked := town.Tailnet.TakeAsked(); len(asked) != 0 {
		t.Fatalf("asked about %q again at once", asked)
	}
	town.look()
	if asked := town.Tailnet.TakeAsked(); !slices.Equal(asked, []string{laptopAddress, phoneAddress}) {
		t.Fatalf("asked about %q, want the devices that are on", asked)
	}
	town.turnOn(serverID)
	town.turnOff(phoneID)
	town.look()
	if asked := town.Tailnet.TakeAsked(); !slices.Equal(asked, []string{laptopAddress, phoneAddress, serverAddress}) {
		t.Fatalf("asked about %q, want also the one that changed", asked)
	}
}

func TestAPlaceStaysWhileTailscaleSaysNothing(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	town.events.take()
	delete(town.Tailnet.Endpoints, phoneAddress)
	town.look()
	town.wantTogether(laptopID, phoneID)
	town.Tailnet.Err = errors.New("no answer")
	town.clock.advance(placeInterval)
	if err := town.service.locate(t.Context()); err == nil {
		t.Fatal("a failure was not reported")
	}
	town.wantTogether(laptopID, phoneID)
	town.wantEvents()
}

func TestARemovedDeviceLeavesNoPlaceBehind(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.look()
	town.peers = nil
	town.look()
	var kept int
	if err := town.pool.QueryRow(t.Context(), "SELECT count(*) FROM device_places").Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("%d places are kept, %v", kept, err)
	}
}

func TestOnlyTheOwnerReadsWhereADeviceIs(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), tagged(server(), "tag:server"))
	var log strings.Builder
	town.service.dependencies.Logger = slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.put(serverAddress, firstPublic, "192.168.7.40")
	town.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID}}
	town.look()
	town.change(serverID, map[string]any{"macAddress": serverMAC})

	for name, test := range map[string]struct {
		caller identity.Caller
		sees   []string
	}{
		"the owner":        {coretest.Caller, []string{laptopID, phoneID, serverID}},
		"another login":    {identity.Caller{Login: "friend@example.com", DeviceID: "n9"}, []string{serverID}},
		"a tagged machine": {identity.Caller{Login: "me@example.com", Tags: []string{"tag:server"}, DeviceID: serverID}, nil},
	} {
		api := coretest.Serve(t, town.service, test.caller)
		response := api.Get("/devices")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		var sees []string
		for _, device := range coretest.Decode[DeviceList](t, response.Body.Bytes()).Items {
			if device.Place != nil {
				sees = append(sees, device.ID)
			}
			if device.Place == nil && (device.Connection != nil || device.WakeHelp != nil && len(device.WakeHelp.Helpers) > 0) {
				t.Errorf("%s reads %+v about %s", name, device, device.ID)
			}
		}
		if !slices.Equal(sees, test.sees) {
			t.Errorf("%s sees where %q are, want %q", name, sees, test.sees)
		}
	}
	if strings.Contains(log.String(), firstPublic) || strings.Contains(log.String(), "192.168.7.") {
		t.Fatalf("the log says where devices are: %s", log.String())
	}
}
