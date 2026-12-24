package devices

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	serverAddress = "100.64.0.3"
	phonePath     = "/devices/" + phoneID + "/neighbours"
)

func newStreet(t *testing.T) *bench {
	t.Helper()
	street := newBench(t, phone(), server())
	street.Tailnet.Endpoints = map[string][]string{
		serverAddress: {"198.51.100.7:1024", "192.168.0.40:41641", "[2001:db8::1]:41641", "172.17.0.1:41641"},
	}
	street.asPhone(identity.Caller{Login: "me@example.com", DeviceID: phoneID})
	return street
}

func (b *bench) asPhone(caller identity.Caller) {
	b.api = coretest.Serve(b.t, b.service, caller)
}

func (b *bench) sought() []SoughtComputer {
	b.t.Helper()
	response := b.api.Get(phonePath)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[SoughtComputerList](b.t, response.Body.Bytes()).Items
}

func (b *bench) phoneFinds(found ...FoundCard) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.api.Put(phonePath, map[string]any{"items": found}).Code, http.StatusNoContent)
}

func foundCard(ending, address string) FoundCard {
	return FoundCard{DeviceID: serverID, MACAddress: "00:00:5e:00:53:" + ending, Address: address, Router: "00:00:5e:00:53:ff"}
}

func TestAPhoneFindsTheCardOfAComputerBesideIt(t *testing.T) {
	t.Parallel()
	street := newStreet(t)
	sought := street.sought()
	if len(sought) != 1 || sought[0].DeviceID != serverID || sought[0].Address != serverAddress {
		t.Fatalf("sought = %+v, want the server", sought)
	}
	if want := []string{"192.168.0.40:41641", "172.17.0.1:41641"}; !slices.Equal(sought[0].Endpoints, want) {
		t.Fatalf("endpoints = %q, want %q", sought[0].Endpoints, want)
	}
	street.phoneFinds(foundCard("09", "192.168.0.40/24"))
	street.wantCards(serverID, "09  unknown neighbour")
	street.wantEvents(updated(serverID))
	if left := street.sought(); len(left) != 0 {
		t.Fatalf("sought = %+v, want nothing for a day", left)
	}
	street.clock.advance(neighbourLasts)
	if again := street.sought(); len(again) != 1 {
		t.Fatalf("sought = %+v, want the server again", again)
	}
}

func TestAPhoneIsNotBelievedAboutWhatNobodyAsked(t *testing.T) {
	t.Parallel()
	street := newStreet(t)
	if err := street.reportCards(laptopID, cardOf("01", "Ethernet", nodelink.MediumWired)); err != nil {
		t.Fatal(err)
	}
	ofPhone := foundCard("09", "192.168.0.40/24")
	ofPhone.DeviceID = phoneID
	unknown := foundCard("09", "192.168.0.40/24")
	unknown.DeviceID = "n9"
	street.phoneFinds(
		foundCard("09", "192.168.0.4/24"),
		foundCard("09", "198.51.100.7/24"),
		foundCard("09", "192.168.0.40"),
		foundCard("01", "192.168.0.40/24"),
		FoundCard{DeviceID: serverID, MACAddress: "02:00:5e:00:53:09", Address: "192.168.0.40/24"},
		FoundCard{DeviceID: serverID, MACAddress: "not a card", Address: "192.168.0.40/24"},
		ofPhone,
		unknown,
	)
	street.wantCards(serverID)
	street.wantCards(phoneID)
}

func TestAPhoneReplacesNothingThatIsKnownBetter(t *testing.T) {
	t.Parallel()
	street := newStreet(t)
	street.serverReports(cardOf("02", "Ethernet", nodelink.MediumWired))
	if sought := street.sought(); len(sought) != 0 {
		t.Fatalf("sought = %+v, want nothing for a computer that spoke for itself", sought)
	}
	street.phoneFinds(foundCard("09", "192.168.0.40/24"))
	street.wantCards(serverID, "02 Ethernet wired computer")

	typed := newStreet(t)
	typed.change(serverID, map[string]any{"macAddress": serverMAC})
	typed.phoneFinds(foundCard("09", "192.168.0.40/24"))
	typed.wantCards(serverID)
}

func TestOneCardIsNotGivenToTwoComputers(t *testing.T) {
	t.Parallel()
	street := newStreet(t)
	street.sync(phone(), server(), peerOf("n4", "desk", "windows", "100.64.0.4"))
	street.Tailnet.Endpoints["100.64.0.4"] = []string{"192.168.0.41:41641"}
	second := foundCard("09", "192.168.0.41/24")
	second.DeviceID = "n4"
	street.phoneFinds(foundCard("09", "192.168.0.40/24"), second)
	street.wantCards(serverID, "09  unknown neighbour")
	street.wantCards("n4")
}

func TestOnlyAPhoneWithALoginLooksForNeighbours(t *testing.T) {
	t.Parallel()
	street := newStreet(t)
	refused := map[string]identity.Caller{
		"another device": {Login: "me@example.com", DeviceID: laptopID},
		"a tagged phone": {DeviceID: phoneID, Tags: []string{"tag:kiosk"}},
	}
	for name, caller := range refused {
		street.asPhone(caller)
		coretest.WantStatus(t, street.api.Get(phonePath).Code, http.StatusForbidden)
		response := street.api.Put(phonePath, map[string]any{"items": []FoundCard{foundCard("09", "192.168.0.40/24")}})
		if response.Code != http.StatusForbidden {
			t.Fatalf("%s got %d, want 403", name, response.Code)
		}
	}
	street.asPhone(coretest.Caller)
	coretest.WantStatus(t, street.api.Get("/devices/"+laptopID+"/neighbours").Code, http.StatusForbidden)
	street.wantCards(serverID)
}
