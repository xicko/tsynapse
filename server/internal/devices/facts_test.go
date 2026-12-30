package devices

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) wantFacts(deviceID string, want DeviceFacts) {
	b.t.Helper()
	if got := b.device(deviceID).Facts; got == nil || *got != want {
		b.t.Fatalf("facts = %+v, want %+v", got, want)
	}
}

func TestReportFacts(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	if bench.device(laptopID).Facts != nil {
		t.Fatal("a device has facts that nobody reported")
	}
	facts := DeviceFacts{Kind: "phone", Model: "Test Phone 6", System: "Android 16", ChosenName: "My phone", AppVersion: "1.2.0"}
	report := func(deviceID string, body any) int {
		return bench.api.Put("/devices/"+deviceID+"/facts", body).Code
	}

	coretest.WantStatus(t, report(laptopID, facts), http.StatusNoContent)
	bench.wantFacts(laptopID, facts)
	bench.wantEvents(updated(laptopID))

	coretest.WantStatus(t, report(laptopID, facts), http.StatusNoContent)
	bench.wantEvents()

	facts.ReceivesFiles, facts.ReceivesCopies, facts.ReceivesChats, facts.FetchesStraight = true, true, true, true
	coretest.WantStatus(t, report(laptopID, facts), http.StatusNoContent)
	bench.wantFacts(laptopID, facts)
	bench.wantEvents(updated(laptopID))
	if known, err := bench.service.Find(t.Context(), laptopID); err != nil || !known.ReceivesFiles || !known.ReceivesCopies || !known.ReceivesChats || !known.FetchesStraight {
		t.Fatalf("the hub knows %+v, %v", known, err)
	}

	facts.System, facts.ReceivesFiles, facts.ReceivesCopies, facts.ReceivesChats, facts.FetchesStraight = "Android 17", false, false, false, false
	coretest.WantStatus(t, report(laptopID, facts), http.StatusNoContent)
	bench.wantFacts(laptopID, facts)
	bench.wantEvents(updated(laptopID))

	coretest.WantStatus(t, report(phoneID, facts), http.StatusForbidden)
	coretest.WantStatus(t, report(laptopID, DeviceFacts{Kind: "toaster"}), http.StatusUnprocessableEntity)
	coretest.WantStatus(t, report(laptopID, DeviceFacts{Kind: "phone", Model: strings.Repeat("a", 101)}), http.StatusUnprocessableEntity)
	bench.wantFacts(laptopID, facts)
	if bench.device(phoneID).Facts != nil {
		t.Fatal("another device received the facts")
	}
}

func TestReportMachine(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	machine := nodelink.Machine{Kind: "toaster", Model: " Mac\x00 mini\u202e M9 ", System: strings.Repeat("x", 200)}
	if err := bench.service.ReportMachine(t.Context(), phoneID, machine, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	bench.wantFacts(phoneID, DeviceFacts{Kind: "unknown", Model: "Mac mini M9", System: strings.Repeat("x", longestName), AppVersion: "0.1.0"})
	if err := bench.service.ReportMachine(t.Context(), "not-synced-yet", machine, ""); err != nil {
		t.Fatalf("a computer that is newer than the last look at the tailnet: %v", err)
	}
}

func TestWhatADeviceSaysAboutItselfChangesNoRight(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	before, err := bench.service.Find(t.Context(), laptopID)
	if err != nil {
		t.Fatal(err)
	}
	claims := DeviceFacts{Kind: "phone", Model: "Test Phone 6", System: "Android 16", ChosenName: "My phone"}
	coretest.WantStatus(t, bench.api.Put("/devices/"+laptopID+"/facts", claims).Code, http.StatusNoContent)
	bench.wantFacts(laptopID, claims)
	after, err := bench.service.Find(t.Context(), laptopID)
	if err != nil || after.OS != before.OS || after.OwnerLogin != before.OwnerLogin || after.OS == "android" {
		t.Fatalf("the hub takes it for %+v, and before for %+v: %v", after, before, err)
	}
}
