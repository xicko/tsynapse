package devices

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/care"
)

const homeIsOffline = "Home: offline since 14:05: server, tablet and tv are offline. Check that the router there has power and internet."

type farHome struct {
	*town
	care   *care.Service
	steady habits
	heard  int
}

func newFarHome(t *testing.T, always ...string) *farHome {
	t.Helper()
	made := &farHome{town: newTown(t, server(), tv(), tablet()), steady: habits{}}
	made.Settings.Values.TimeZone = "Europe/Berlin"
	for _, deviceID := range always {
		made.steady[deviceID] = true
	}
	made.restartHub()
	made.put(laptopAddress, firstPublic)
	made.put(serverAddress, secondPublic, "192.168.9.40")
	made.put(tvAddress, secondPublic, "192.168.9.50")
	made.put(tabletAddress, secondPublic, "192.168.9.24")
	made.pass(5)
	made.wantTogether(serverID, tvID, tabletID)
	made.wantHome(serverID, tvID, tabletID)
	made.wantTold()
	return made
}

func (h *farHome) restartHub() {
	h.start()
	h.service.UseHabits(h.steady)
	h.care = care.New(h.Dependencies, h.service.Checks())
}

func (h *farHome) pass(minutes int) {
	h.t.Helper()
	for range minutes {
		h.sync(h.peers...)
		h.sync(h.peers...)
		if err := h.service.locate(h.t.Context()); err != nil {
			h.t.Fatal(err)
		}
		if err := h.care.Look(h.t.Context()); err != nil {
			h.t.Fatal(err)
		}
	}
}

func (h *farHome) wantTold(want ...string) {
	h.t.Helper()
	var got []string
	sent := h.Push.Sent()
	for _, message := range sent[h.heard:] {
		got = append(got, message.Title.String()+": "+message.Body.String())
	}
	h.heard = len(sent)
	if !slices.Equal(got, want) {
		h.t.Fatalf("at %s the owner hears %q, want %q", h.clock.read().Format(time.TimeOnly), got, want)
	}
}

func TestAHomeThatGoesOfflineIsOneMessage(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.pass(4)
	home.wantTold()
	home.pass(3)
	home.wantTold(homeIsOffline)
	home.pass(60)
	home.wantTold()

	home.turnOn(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold("Solved: Home is online again.")

	home.turnOff(serverID, tvID, tabletID)
	home.pass(8)
	home.wantTold("Home: offline since 15:32: server, tablet and tv are offline. Check that the router there has power and internet.")
}

func TestOneDeviceAfterTheOtherIsStillOneMessage(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(tvID)
	home.pass(1)
	home.turnOff(tabletID)
	home.pass(1)
	home.turnOff(serverID)
	home.pass(6)
	home.wantTold("Home: offline since 14:07: server, tablet and tv are offline. Check that the router there has power and internet.")
	home.turnOn(tvID)
	home.pass(1)
	home.turnOn(serverID, tabletID)
	home.pass(20)
	home.wantTold("Solved: Home is online again.")
}

func TestARestartOfTheHubLosesNoMessageAndRepeatsNone(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(tvID)
	home.pass(1)
	home.restartHub()
	home.pass(1)
	home.wantTold()
	home.pass(2)
	home.wantTold("tv: Now offline")
	home.turnOn(tvID)
	home.pass(2)
	home.wantTold("tv: Now online")

	home.turnOff(serverID, tvID, tabletID)
	home.pass(4)
	home.restartHub()
	home.pass(3)
	home.wantTold("Home: offline since 14:11: server, tablet and tv are offline. Check that the router there has power and internet.")
	home.restartHub()
	home.turnOn(tvID, tabletID)
	home.pass(5)
	home.restartHub()
	home.pass(3)
	home.wantTold("Solved: Home is online again. Still off: server.")
}

func TestAShortBreakAtHomeIsNoMessage(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.pass(3)
	home.turnOn(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold()
}

func TestWhoStaysOffAfterAnOutageIsNamed(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.pass(30)
	home.wantTold(homeIsOffline)
	home.turnOn(tvID)
	home.pass(3)
	home.wantTold()
	home.pass(4)
	home.wantTold("Solved: Home is online again. Still off: server and tablet.")
	home.pass(5)
	home.wantTold("server should be on, but is offline: Check whether it has power and a network. If it may be off, say so in its settings under Always on.")
	home.turnOn(serverID, tabletID)
	home.pass(3)
	home.wantTold("tablet: Now online", "Solved: server is on again.")
}

func TestASingleDeviceIsToldAsBefore(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		always, linked []string
		tooEarly       int
		inTime         int
	}{
		"a node there still answers":        {always: []string{serverID}, linked: []string{serverID}, inTime: 1},
		"nothing there proves an outage":    {inTime: 1},
		"nobody can say yet if more follow": {always: []string{serverID}, tooEarly: 3, inTime: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			home := newFarHome(t, test.always...)
			home.Nodes.Linked = test.linked
			home.turnOff(tvID)
			home.pass(test.tooEarly)
			home.wantTold()
			home.pass(test.inTime)
			home.wantTold("tv: Now offline")
			home.pass(20)
			home.wantTold()
			home.turnOn(tvID)
			home.pass(1)
			home.wantTold("tv: Now online")
		})
	}
}

func TestDevicesThatMayBeOffMakeNoOutage(t *testing.T) {
	t.Parallel()
	home := newFarHome(t)
	home.turnOff(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold("3 devices: Now offline: server, tablet, tv")
}

func TestThePlaceOfTheHubIsNeverOffline(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.put(laptopAddress, secondPublic, "192.168.9.20")
	home.pass(3)
	home.wantTogether(laptopID, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.pass(8)
	home.wantTold("2 devices: Now offline: tablet, tv")
	home.pass(4)
	home.wantTold("server should be on, but is offline: Check whether it has power and a network. If it may be off, say so in its settings under Always on.")
}

func TestAnOutageThatTheHubSleptThroughIsStillOneMessage(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.pass(8)
	home.wantTold(homeIsOffline)
	home.clock.advance(30 * time.Minute)
	home.restartHub()
	home.pass(5)
	home.wantTold()
	home.turnOn(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold("Solved: Home is online again.")
}

func TestAHubThatWasCutOffItselfBlamesNoHome(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.Tailnet.Value.Self.Online = false
	for range 12 {
		if err := home.service.sync(t.Context()); err == nil {
			t.Fatal("a hub that is cut off reads the devices")
		}
		if err := home.care.Look(t.Context()); err != nil {
			t.Fatal(err)
		}
		home.clock.advance(time.Minute)
	}
	home.wantTold("The hub does not see your tailnet: Run tailscale status on the computer of the hub. The log of the hub has the reason.")
	home.peers = append(home.peers, laptop())
	home.turnOff(serverID, tvID, tabletID)
	for _, peer := range home.peers {
		peer.LastSeen = home.clock.read().Add(-12 * time.Minute)
	}
	home.pass(2)
	home.turnOn(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold("Solved: The hub sees your tailnet again.")
}

func TestAHubThatStartsAgainAfterAPowerCutBlamesNoHome(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.clock.advance(12 * time.Minute)
	home.restartHub()
	home.pass(2)
	home.turnOn(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold("3 devices: Now online: server, tablet, tv")
}

func TestAnOutageDuringAPowerCutOfTheHubIsToldSoonAfter(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.turnOff(serverID, tvID, tabletID)
	home.clock.advance(12 * time.Minute)
	home.restartHub()
	home.pass(4)
	home.wantTold(homeIsOffline)
	home.turnOn(serverID, tvID, tabletID)
	home.pass(20)
	home.wantTold("Solved: Home is online again.")
}

func TestAPhoneThatAnswersFromElsewhereHidesNoOutage(t *testing.T) {
	t.Parallel()
	home := newFarHome(t, serverID)
	home.Tailnet.Reachable = map[string]bool{tabletAddress: true}
	home.turnOff(serverID, tvID, tabletID)
	home.pass(7)
	home.wantTold("Home: offline since 14:05: server and tv are offline. Check that the router there has power and internet.")
}
