package files

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type app struct {
	*harness
	hub     *fakeHub
	archive string
	fetcher *Fetcher
}

func (h *harness) openApp(hub *fakeHub, archive string) *app {
	h.t.Helper()
	received, err := openFolder(h.directory, downloadSuffix)
	if err != nil {
		h.t.Fatal(err)
	}
	received.measure = func(string) (diskspace.Space, error) { return diskspace.Space{Free: plentyOfRoom}, nil }
	opened, err := openFetcher(received, archive, hub, slog.New(slog.DiscardHandler))
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(opened.Close)
	return &app{harness: h, hub: hub, archive: archive, fetcher: opened}
}

func (a *app) openAgain() *app {
	a.t.Helper()
	a.fetcher.Close()
	return a.openApp(a.hub, a.archive)
}

func orderOf(fileID, name string, content []byte) Order {
	return Order{Request: "download-" + fileID, FileID: fileID, Name: name, SizeBytes: int64(len(content)), SHA256: hashOf(content)}
}

func (a *app) wantEnd(order Order, want End) {
	a.t.Helper()
	if got := a.fetcher.Fetch(a.t.Context(), order, func(int64) {}); got != want {
		a.t.Fatalf("the download ended with %q, want %q", got, want)
	}
}

func (a *app) stopAt(order Order, reached int64) {
	a.t.Helper()
	ctx, stop := context.WithCancel(a.t.Context())
	defer stop()
	a.hub.answer = func(_ string, offset int) *http.Response {
		response := a.hub.rest(order.FileID, offset, int(reached))
		response.Body = stoppingBody{Reader: response.Body, stop: stop, stopped: ctx.Done()}
		return response
	}
	a.fetcher.Fetch(ctx, order, func(int64) {})
	a.hub.answer = nil
}

type stoppingBody struct {
	io.Reader
	stop    func()
	stopped <-chan struct{}
}

func (b stoppingBody) Read(target []byte) (int, error) {
	count, err := b.Reader.Read(target)
	if err == nil {
		return count, nil
	}
	b.stop()
	<-b.stopped
	return count, context.Canceled
}

func (stoppingBody) Close() error { return nil }

func TestADownloadOfTheAppGoesOnAtItsByteAfterARestart(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(1_000_000, 1)
		hub.store("f1", "film.mp4", content)
		order := orderOf("f1", "film.mp4", content)
		first := h.openApp(hub, realDirectory(t))
		first.stopAt(order, 600_000)
		if parts := h.parts(); len(parts) != 1 || slices.Contains(h.names(), "film.mp4") {
			t.Fatalf("the folder holds %q", h.names())
		}

		var told []int64
		again := first.openAgain()
		if end := again.fetcher.Fetch(t.Context(), order, func(received int64) { told = append(told, received) }); end != Fetched {
			t.Fatalf("the download ended with %q", end)
		}
		h.wantAsked(hub, 0, 600_000)
		h.wantNames("film.mp4")
		h.wantContent("film.mp4", content)
		if len(told) == 0 || told[0] != 600_000 || !slices.IsSorted(told) {
			t.Fatalf("told %v", told)
		}

		again.wantEnd(order, Fetched)
		h.wantNames("film.mp4")
		order.Request = "wanted once more"
		again.wantEnd(order, Fetched)
		h.wantNames("film (2).mp4", "film.mp4")
	})
}

func TestTheNodeAndTheAppLeaveEachOtherWhatTheyBegan(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		ofNode, ofApp := pattern(100, 1), pattern(100, 2)
		hub.store("f1", "node.txt", ofNode)
		h.collectUntil(hub, map[string]int64{"f1": 60})
		hub.files["f2"] = ofApp
		app := h.openApp(hub, realDirectory(t))
		app.stopAt(orderOf("f2", "app.txt", ofApp), 40)
		h.stop()

		again, app := h.startAgain(), app.openAgain()
		if parts := h.parts(); len(parts) != 2 {
			t.Fatalf("left are %q", parts)
		}
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		app.wantEnd(orderOf("f2", "app.txt", ofApp), Fetched)
		h.wantNames("app.txt", "node.txt")
		h.wantAsked(hub, 0, 0, 60, 40)
	})
}

func TestACancelledDownloadLeavesNothing(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		order := orderOf("f1", "a.txt", content)
		app := h.openApp(hub, realDirectory(t))
		app.stopAt(order, 60)
		app = app.openAgain()
		if end := app.fetcher.Forget(order.Request); end != Forgotten {
			t.Fatalf("the end is %q", end)
		}
		h.wantNames()
		app.openAgain().wantEnd(order, Fetched)
		h.wantAsked(hub, 0, 0)
	})
}

func TestTheFilesOfAGroupKeepTheirFolders(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		app := h.openApp(hub, realDirectory(t))
		for name, folder := range map[string]string{"a.jpg": "", "b.jpg": "day 1", "c.jpg": "../day 1"} {
			hub.store(name, name, []byte(name))
			order := orderOf(name, name, []byte(name))
			order.Folder, order.Group = folder, &nodelink.FileGroup{Key: "g1", Name: "Trip", Count: 3}
			app.wantEnd(order, Fetched)
		}
		h.wantNames("Trip")
		h.wantContent(filepath.Join("Trip", "a.jpg"), []byte("a.jpg"))
		h.wantContent(filepath.Join("Trip", "day 1", "b.jpg"), []byte("b.jpg"))
	})
}

func TestADownloadSaysWhyItEnded(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		app := h.openApp(hub, realDirectory(t))
		app.wantEnd(orderOf("f2", "a.txt", content), Gone)
		app.wantEnd(orderOf("f1", "a.txt", pattern(100, 2)), Damaged)
		app.wantEnd(Order{Request: "r", FileID: "f1", SizeBytes: 100, SHA256: "../x"}, Damaged)
		hub.answer = func(string, int) *http.Response { return nil }
		app.wantEnd(orderOf("f1", "a.txt", content), Away)
		hub.answer = nil
		app.fetcher.ledger.folder.measure = func(string) (diskspace.Space, error) { return diskspace.Space{Free: reservedBytes}, nil }
		app.wantEnd(orderOf("f1", "a.txt", content), Full)
		h.wantNames()
		if err := os.Remove(h.directory); err != nil {
			t.Fatal(err)
		}
		app.fetcher.ledger.folder.measure = func(string) (diskspace.Space, error) { return diskspace.Space{Free: plentyOfRoom}, nil }
		app.wantEnd(orderOf("f1", "a.txt", content), Shut)
		if err := os.Mkdir(h.directory, folderMode); err != nil {
			t.Fatal(err)
		}
	})
}
