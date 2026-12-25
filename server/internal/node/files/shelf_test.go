package files

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var december = time.Date(2026, 12, 20, 18, 2, 0, 0, time.UTC)

func onShelf(key, name, device string, takenAt time.Time, content []byte) nodelink.FileExpect {
	wanted := described(name, content)
	wanted.Key, wanted.SenderName = key, device
	wanted.Shelf = &nodelink.FileShelf{Kind: nodelink.ShelfScreenshot, TakenAt: takenAt}
	return wanted
}

func (h *harness) shelve(wanted nodelink.FileExpect, content []byte) {
	h.t.Helper()
	sent := h.introduce(wanted)
	if !sent.Shelved {
		h.t.Fatal("the computer does not say that it knows the shelf")
	}
	sent.wantAppended(sent.append(0, content), int64(len(content)), "complete")
}

func TestAShelfIsSortedByDeviceAndMonth(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	november := december.AddDate(0, -1, 0)
	for index, sent := range []struct {
		name, device string
		takenAt      time.Time
	}{
		{"a.png", "Sample 10 Pro", december},
		{"b.png", "Sample 10 Pro", december},
		{"a.png", "Sample 10 Pro", november},
		{"a.png", "Pocket phone", december},
		{"a.png", "../..", december},
		{"a.png", " ", december},
	} {
		content := pattern(10+index, 1)
		h.shelve(onShelf(fmt.Sprintf("request-%d", index), sent.name, sent.device, sent.takenAt, content), content)
	}
	h.wantTree(
		"Screenshots/Sample 10 Pro/2026-12/a.png",
		"Screenshots/Sample 10 Pro/2026-12/b.png",
		"Screenshots/Sample 10 Pro/2026-11/a.png",
		"Screenshots/Pocket phone/2026-12/a.png",
		"Screenshots/_/2026-12/a.png",
		"Screenshots/phone/2026-12/a.png",
	)
	found, err := os.Stat(filepath.Join(h.directory, "Screenshots/Sample 10 Pro/2026-12/a.png"))
	if err != nil || !found.ModTime().Equal(december) {
		t.Fatalf("the file has the time %v, want %v: %v", found.ModTime(), december, err)
	}
}

func TestNobodyIsToldAboutAShelf(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	wanted := onShelf("request-1", "a.png", "phone", december, content)
	h.shelve(wanted, content)
	again := h.introduce(wanted)
	if got := again.received(); got != int64(len(content)) {
		t.Fatalf("the same screenshot is asked for again from %d", got)
	}
	h.wantTree("Screenshots/phone/2026-12/a.png")
	if untold := h.ledger.untold(); len(untold) != 0 {
		t.Fatalf("the hub would hear about %+v", untold)
	}
	h.announcer.close()
	if told := h.told.String(); told != "" {
		t.Fatalf("the computer told %s", told)
	}
}

func TestAnUnknownShelfIsNotPromised(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	wanted := described("a.png", pattern(10, 1))
	if h.introduce(wanted).Shelved {
		t.Fatal("a file without a shelf is said to be on one")
	}
	wanted.Key, wanted.Shelf = "request-2", &nodelink.FileShelf{Kind: "hologram", TakenAt: december}
	if h.introduce(wanted).Shelved {
		t.Fatal("the computer promised a shelf that it does not know")
	}
}

func TestATimeThatCannotBeIsNotKept(t *testing.T) {
	t.Parallel()
	for _, impossible := range []time.Time{{}, time.Unix(0, 0), december.AddDate(0, 0, 2), december.AddDate(9000, 0, 0)} {
		placed := shelfOf(onShelf("request-1", "a.png", "phone", impossible, nil), december)
		if !placed.takenAt.Equal(december) {
			t.Errorf("a screenshot of %v keeps %v", impossible, placed.takenAt)
		}
	}
}
