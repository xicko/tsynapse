package files

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (h *fakeHub) told() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	files := []string{}
	for _, report := range h.delivered {
		files = append(files, report.FileID+report.Problem)
	}
	return files
}

func TestSmallFilesOvertakeALargeOne(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		large := pattern(100, 1)
		hub.store("f1", "large.mp4", large)
		hub.store("f2", "small.pdf", pattern(10, 2))
		executor := newExecutor(h, hub)
		executor.lanes = newLanes(50)
		limited := &limitedHub{fakeHub: hub, sends: map[string]int64{"f1": 60}}
		executor.deliveries.content = limited
		ctx, stop := context.WithCancel(t.Context())
		finished := make(chan error, 1)
		go func() { finished <- executor.Run(ctx, hub) }()
		want := func(files ...string) {
			t.Helper()
			synctest.Wait()
			if got := hub.told(); !slices.Equal(got, files) {
				t.Fatalf("arrived %v, want %v", got, files)
			}
		}
		want("f2")
		hub.store("f3", "photo.jpg", pattern(20, 3))
		look := executor.Handlers(hub)[nodelink.MethodFilesLook]
		if _, err := look(t.Context(), nil, nil); err != nil {
			t.Fatal(err)
		}
		want("f2", "f3")
		hub.mutex.Lock()
		limited.sends = nil
		hub.mutex.Unlock()
		until.StillAfter(usualPatience.silent + restBetween)
		want("f2", "f3", "f1")
		h.wantContent("large.mp4", large)
		stop()
		if err := until.Received(t, finished); err != nil {
			t.Fatal(err)
		}
	})
}

func TestTheShortestRestComesFirst(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.bin", pattern(100, 1))
		hub.store("f2", "b.bin", pattern(30, 2))
		hub.store("f3", "c.bin", pattern(20, 3))
		first := hub.waiting
		hub.waiting = slices.Clone(first[:1])
		h.collectUntil(hub, map[string]int64{"f1": 75})
		hub.waiting = first
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		if got, want := hub.told(), []string{"f3", "f1", "f2"}; !slices.Equal(got, want) {
			t.Fatalf("arrived %v, want %v", got, want)
		}
	})
}

type announcingHub struct {
	*fakeHub
	announce func()
}

func (a *announcingHub) FileContent(ctx context.Context, id string, offset int64) (*http.Response, error) {
	if a.announce != nil {
		a.announce()
		a.announce = nil
	}
	return a.fakeHub.FileContent(ctx, id, offset)
}

func TestANewSmallerFileComesNext(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.bin", pattern(20, 1))
		hub.store("f2", "b.bin", pattern(30, 2))
		collected := h.deliveriesFrom(hub)
		own := newLanes(smallFile)[0]
		source := &announcingHub{fakeHub: hub, announce: func() {
			hub.store("f3", "c.bin", pattern(10, 3))
			own.look.ring()
		}}
		collected.content = source
		collected.collect(t.Context(), hub, own)
		if got, want := hub.told(), []string{"f1", "f3", "f2"}; !slices.Equal(got, want) {
			t.Fatalf("arrived %v, want %v", got, want)
		}
	})
}
