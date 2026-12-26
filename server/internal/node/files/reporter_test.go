package files

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (h *harness) receiveDirectly(name string) nodelink.FileReceived {
	h.t.Helper()
	content := pattern(100, 1)
	wanted := described(name, content)
	wanted.Key = "key of " + name
	sent := h.introduce(wanted)
	sent.wantAppended(sent.append(0, content), 100, "complete")
	return nodelink.FileReceived{SenderID: sender, Key: wanted.Key, Name: name, SizeBytes: 100}
}

func TestTheHubIsToldOnceAboutAFileThatCameDirectly(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	hub := &fakeHub{refuses: errors.New("the hub is away")}
	first := h.receiveDirectly("a.txt")
	select {
	case <-h.reporter.news:
	default:
		t.Fatal("the reporter did not hear about the file")
	}
	h.reporter.report(t.Context(), hub)
	h.stop()

	h = h.startAgain()
	second := h.receiveDirectly("b.txt")
	hub.refuses = nil
	for range 2 {
		h.reporter.report(t.Context(), hub)
	}
	for index := range hub.received {
		hub.received[index].SecondsAgo = 0
	}
	if want := []nodelink.FileReceived{first, second}; !slices.Equal(hub.received, want) {
		t.Fatalf("the hub was told %+v, want %+v", hub.received, want)
	}
	h.stop()
	h = h.startAgain()
	h.reporter.report(t.Context(), hub)
	if len(hub.received) != 2 {
		t.Fatalf("the hub was told again after a restart: %+v", hub.received)
	}
}

func TestAnOldHubIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	hub := &fakeHub{refuses: nodelink.Errorf(nodelink.CodeUnknownMethod, "files.received is not known")}
	h.receiveDirectly("a.txt")
	h.reporter.report(t.Context(), hub)
	if left := h.ledger.untold(); len(left) != 0 {
		t.Fatalf("still wants to tell %+v", left)
	}
}

func TestALateReportSaysWhenTheFileCame(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		h.ledger.finish(transfer{key: "k", storedAs: "k", sum: "s", direct: &nodelink.FileReceived{Key: "k"}})
		away := 20 * 24 * time.Hour
		until.StillAfter(away)
		h.ledger.sweep(time.Now())
		h.reporter.report(t.Context(), hub)
		if len(hub.received) != 1 || hub.received[0].SecondsAgo != int64(away/time.Second) {
			t.Fatalf("the hub was told %+v", hub.received)
		}
		h.ledger.sweep(time.Now())
		if h.ledger.has("k", "s") {
			t.Fatal("a file that arrived 20 days ago is still remembered")
		}
	})
}

func TestAFileFromTheHubIsNotReportedAsDirect(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.reporter.report(t.Context(), hub)
		if len(hub.received) != 0 {
			t.Fatalf("the hub was told %+v", hub.received)
		}
	})
}
