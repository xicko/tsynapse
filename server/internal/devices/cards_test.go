package devices

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func cardOf(ending, name string, medium nodelink.CardMedium) nodelink.WakeCard {
	return nodelink.WakeCard{
		MACAddress: "00:00:5e:00:53:" + ending,
		Name:       name,
		Medium:     medium,
		Address:    netip.MustParsePrefix("192.0.2.17/24"),
		Router:     "00:00:5e:00:53:ff",
	}
}

func (b *bench) report(nodeID string, report nodelink.WakeCards) error {
	b.t.Helper()
	body, err := json.Marshal(report)
	if err != nil {
		b.t.Fatal(err)
	}
	_, err = b.service.LinkHandlers(nodeID)[nodelink.MethodWakeCards](b.t.Context(), body, nil)
	return err
}

func (b *bench) reportCards(deviceID string, cards ...nodelink.WakeCard) error {
	b.t.Helper()
	return b.report(deviceID, nodelink.WakeCards{Cards: cards})
}

func (b *bench) serverReports(cards ...nodelink.WakeCard) {
	b.t.Helper()
	if err := b.reportCards(serverID, cards...); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) wantCards(deviceID string, want ...string) {
	b.t.Helper()
	var got []string
	for _, card := range b.device(deviceID).NetworkCards {
		got = append(got, fmt.Sprintf("%s %s %s %s", card.MACAddress[15:], card.Name, card.Medium, card.Source))
	}
	if !slices.Equal(got, want) {
		b.t.Fatalf("cards = %q, want %q", got, want)
	}
}

func TestCardsAreListedBestFirst(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	second := cardOf("02", "Ethernet 2", nodelink.MediumWired)
	second.Router = ""
	bench.serverReports(
		cardOf("11", "Wi-Fi", nodelink.MediumWireless),
		second,
		cardOf("01", "Ethernet", nodelink.MediumWired),
		cardOf("21", "Ne\x00w\x1b[31m", "satellite"),
	)
	bench.wantEvents(updated(serverID))
	bench.wantCards(serverID, "01 Ethernet wired computer", "02 Ethernet 2 wired computer", "11 Wi-Fi wireless computer", "21 New[31m unknown computer")
	bench.wantCards(laptopID)

	listed := coretest.Decode[DeviceList](t, bench.api.Get("/devices").Body.Bytes()).Items
	if len(listed[0].NetworkCards) != 0 || len(listed[1].NetworkCards) != 4 {
		t.Fatalf("the list has %+v", listed)
	}
}

func TestOnlyAddressesThatCannotChangeAreStored(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	nowhere := cardOf("05", "nowhere", nodelink.MediumWired)
	nowhere.Address = netip.Prefix{}
	made := func(address string) nodelink.WakeCard {
		card := cardOf("01", "made up", nodelink.MediumWired)
		card.MACAddress = address
		return card
	}
	bench.serverReports(
		nowhere, made("02:42:00:00:00:01"), made("01:00:5e:00:53:01"), made("00:00:00:00:00:00"), made("ff:ff:ff:ff:ff:ff"), made(""), made("00:00:5e:00:53:01:02:03"),
	)
	bench.wantCards(serverID)
	bench.wantEvents()

	many := slices.Repeat([]nodelink.WakeCard{cardOf("01", "Ethernet", nodelink.MediumWired)}, mostReportedCards+1)
	if err := bench.reportCards(serverID, many...); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a report that is too long gave %v", err)
	}
	if err := bench.reportCards("n404", cardOf("01", "Ethernet", nodelink.MediumWired)); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("an unknown device gave %v", err)
	}
}

func TestCardsStayWhileTheComputerIsOff(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	bench.serverReports(cardOf("01", "Dock", nodelink.MediumWired), cardOf("11", "Wi-Fi", nodelink.MediumWireless))
	seen := bench.clock.read()
	bench.events.take()

	bench.clock.advance(time.Hour)
	bench.serverReports(cardOf("11", "Wi-Fi", nodelink.MediumWireless))
	bench.wantEvents()
	bench.wantCards(serverID, "01 Dock wired computer", "11 Wi-Fi wireless computer")
	cards := bench.device(serverID).NetworkCards
	if !cards[0].LastSeenAt.Equal(seen) || !cards[1].LastSeenAt.Equal(seen.Add(time.Hour)) {
		t.Fatalf("cards = %+v", cards)
	}

	bench.serverReports()
	bench.sync(offline(server()))
	bench.start()
	bench.wantCards(serverID, "01 Dock wired computer", "11 Wi-Fi wireless computer")

	bench.clock.advance(cardMemory)
	bench.events.take()
	bench.serverReports(cardOf("11", "Wi-Fi", nodelink.MediumWireless))
	bench.wantCards(serverID, "11 Wi-Fi wireless computer")
	bench.wantEvents(updated(serverID))
}

func TestARouterThatIsMissingOnceIsRemembered(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	wantRouter := func(want string) {
		t.Helper()
		cards, err := bench.service.queries.ListCards(t.Context(), serverID)
		if err != nil || len(cards) != 1 || cards[0].RouterMacAddress.String() != want {
			t.Fatalf("cards = %+v, %v, want the router %q", cards, err, want)
		}
	}
	card := cardOf("01", "Ethernet", nodelink.MediumWired)
	bench.serverReports(card)
	card.Router = ""
	bench.serverReports(card)
	wantRouter("00:00:5e:00:53:ff")
	card.Address = netip.MustParsePrefix("198.51.100.17/24")
	bench.serverReports(card)
	wantRouter("")
}

func TestOnlyTheNewestCardsAreKept(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	for number := range mostKeptCards + 3 {
		bench.serverReports(cardOf(fmt.Sprintf("%02x", number), "Dock", nodelink.MediumWired))
		bench.clock.advance(time.Minute)
	}
	cards := bench.device(serverID).NetworkCards
	if len(cards) != mostKeptCards || cards[0].MACAddress != "00:00:5e:00:53:0a" || cards[mostKeptCards-1].MACAddress != "00:00:5e:00:53:03" {
		t.Fatalf("cards = %+v", cards)
	}
}

func TestATypedAddressWinsOverFoundOnes(t *testing.T) {
	t.Parallel()
	bench, _ := newWakeBench(t, nil)
	var asked []string
	bench.Nodes.Capable[nodelink.CapabilityWake] = []string{laptopID}
	bench.Nodes.Handlers[nodelink.MethodWakeSend] = func(_ string, parameters any) (any, error) {
		request := parameters.(nodelink.WakeSend)
		if request.MACAddress != request.MACAddresses[0] {
			t.Errorf("an old node would send to %s, a new one to %v", request.MACAddress, request.MACAddresses)
		}
		asked = request.MACAddresses
		return struct{}{}, nil
	}
	bench.serverReports(
		cardOf("11", "Wi-Fi", nodelink.MediumWireless), cardOf("02", "Dock", nodelink.MediumWired), cardOf("03", "Ethernet", nodelink.MediumWired),
		cardOf("12", "Wi-Fi 2", nodelink.MediumWireless), cardOf("13", "Wi-Fi 3", nodelink.MediumWireless),
	)
	bench.wake(http.StatusAccepted)
	if !slices.Equal(asked, []string{serverMAC}) {
		t.Fatalf("sent to %q, want only the typed address", asked)
	}
	bench.change(serverID, map[string]any{"macAddress": ""})
	bench.clock.advance(time.Hour)
	bench.wake(http.StatusAccepted)
	want := []string{"00:00:5e:00:53:02", "00:00:5e:00:53:03", "00:00:5e:00:53:11", "00:00:5e:00:53:12"}
	if !slices.Equal(asked, want) {
		t.Fatalf("sent to %q, want %q", asked, want)
	}
}
