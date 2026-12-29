package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type porter struct {
	mutex   sync.Mutex
	isAway  bool
	refuses error
	came    [][]string
	to      []nodelink.ExplorerSpot
}

func (p *porter) Carries() bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return !p.isAway
}

func (p *porter) Carry(_ context.Context, came []Came, to nodelink.ExplorerSpot) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.refuses != nil {
		return p.refuses
	}
	var together []string
	for _, one := range came {
		together = append(together, filepath.Base(one.Path)+" as "+one.As)
	}
	slices.Sort(together)
	p.came, p.to = append(p.came, together), append(p.to, to)
	return nil
}

func (p *porter) want(t *testing.T, want ...string) {
	t.Helper()
	p.mutex.Lock()
	defer p.mutex.Unlock()
	var carried []string
	for index, together := range p.came {
		carried = append(carried, p.to[index].Path+": "+strings.Join(together, ", "))
	}
	slices.Sort(carried)
	if !slices.Equal(carried, want) {
		t.Errorf("carried %q, want %q", carried, want)
	}
}

func inHome(path string) nodelink.ExplorerSpot {
	return nodelink.ExplorerSpot{PlaceID: "home", Path: path}
}

func TestFilesGoOnIntoTheFolderThatTheSenderChose(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		if err := os.WriteFile(filepath.Join(h.directory, "a.jpg"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		h.onward.wish(sender, []string{"key-f1", "key-f2"}, inHome("Trip"))
		h.onward.wish("n-another", []string{"key-f3"}, inHome("Theirs"))
		h.onward.wish(sender, []string{"key-f4"}, inHome("Old"))
		until.StillAfter(time.Second)
		h.onward.wish(sender, []string{"key-f4", "key-f5"}, inHome("New"))
		for id, name := range map[string]string{"f1": "a.jpg", "f2": "b.jpg", "f3": "c.jpg", "f4": "d.jpg"} {
			hub.store(id, name, pattern(10, 1))
		}
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		until.StillAfter(2 * settleTime)

		h.carrier.want(t, "New: d.jpg as d.jpg", "Trip: a (2).jpg as a.jpg, b.jpg as b.jpg")
		if told := h.messages(); len(told) != 1 || !strings.Contains(told[0].Title, "c.jpg") {
			t.Errorf("told %+v, want only the file that stays", told)
		}
	})
}

func TestAFolderGoesOnWhenItIsWhole(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		trip := groupOf("trip-0001", "Trip", 2)
		h.onward.wish(sender, []string{trip.Key}, inHome("Pictures"))
		hub.storeIn(trip, "", "f1", "a.jpg", pattern(10, 1))
		collected := h.deliveriesFrom(hub)
		collected.collectAll(t.Context(), hub)
		until.StillAfter(2 * settleTime)
		h.carrier.want(t)

		hub.storeIn(trip, "day 1", "f2", "b.jpg", pattern(20, 2))
		collected.collectAll(t.Context(), hub)
		until.StillAfter(2 * missingAfter)
		h.carrier.want(t, "Pictures: Trip as Trip")
		if told := h.messages(); len(told) != 0 {
			t.Errorf("told %+v", told)
		}
	})
}

func TestAFileThatCannotGoOnStaysAndIsTold(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		h.carrier.refuses = errors.New("closed")
		h.onward.wish(sender, []string{"key-f1"}, inHome("Trip"))
		hub.store("f1", "a.jpg", pattern(10, 1))
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		until.StillAfter(4 * settleTime)
		h.wantNames("a.jpg")
		if told := h.messages(); len(told) != 1 {
			t.Errorf("told %+v", told)
		}
	})
}

func TestWhatCameBeforeARestartGoesOnAfterIt(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		h.carrier.refuses = errors.New("closing")
		h.onward.wish(sender, []string{"key-f1", "key-f2"}, inHome("Trip"))
		hub.store("f1", "a.jpg", pattern(10, 1))
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.stop()

		again := h.startAgain()
		again.carrier.isAway = true
		again.onward.resume()
		until.StillAfter(2 * settleTime)
		again.carrier.want(t)

		again.carrier.isAway = false
		again.onward.resume()
		again.onward.resume()
		hub.store("f2", "b.jpg", pattern(20, 2))
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		until.StillAfter(2 * settleTime)
		again.carrier.want(t, "Trip: a.jpg as a.jpg, b.jpg as b.jpg")
		again.onward.resume()
		until.StillAfter(2 * settleTime)
		again.carrier.want(t, "Trip: a.jpg as a.jpg, b.jpg as b.jpg")
	})
}
