package files

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func newExecutor(h *harness, hub *fakeHub) *Executor {
	executor := New(config.Node{}, io.Discard, slog.New(slog.DiscardHandler))
	executor.reception = h.reception
	executor.deliveries = h.deliveriesFrom(hub)
	executor.reporter = h.reporter
	return executor
}

func TestTheHubIsAskedOnStartOnANudgeAndNowAndThen(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		executor := newExecutor(h, hub)
		ctx, stop := context.WithCancel(t.Context())
		finished := make(chan error, 1)
		go func() { finished <- executor.Run(ctx, hub) }()
		want := func(asked int) {
			t.Helper()
			synctest.Wait()
			if hub.asked != asked {
				t.Fatalf("asked %d times, want %d", hub.asked, asked)
			}
		}
		const nudges = 3
		lanes := len(executor.lanes)
		want(lanes)
		look := executor.Handlers(hub)[nodelink.MethodFilesLook]
		for range nudges {
			if _, err := look(t.Context(), nil, nil); err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		asked := hub.asked
		if fewest, most := 2*lanes, (1+nudges)*lanes; asked < fewest || asked > most {
			t.Fatalf("asked %d times after %d nudges, want %d to %d", asked, nudges, fewest, most)
		}
		hub.fail(errors.New("the hub is busy"))
		until.StillAfter(lookInterval)
		hub.fail(nil)
		until.StillAfter(lookInterval)
		want(asked + lanes)
		stop()
		if err := until.Received(t, finished); err != nil {
			t.Fatalf("Run() = %v, which would drop the hub link", err)
		}
	})
}

func TestReceivingIsOffWithoutAFolder(t *testing.T) {
	t.Parallel()
	if err := New(config.Node{HubURL: "http://hub"}, io.Discard, slog.New(slog.DiscardHandler)).Available(t.Context()); !errors.Is(err, errNoFolder) {
		t.Fatalf("Available() = %v", err)
	}
	directory := realDirectory(t)
	executor := New(config.Node{HubURL: "http://hub", ReceiveDir: directory}, io.Discard, slog.New(slog.DiscardHandler))
	executor.archive = filepath.Join(realDirectory(t), "files")
	if err := executor.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(executor.Close)
	if entries, err := os.ReadDir(directory); err != nil || len(entries) != 0 {
		t.Fatalf("the check of the folder left %v, %v", entries, err)
	}
	expect := executor.Handlers(nil)[nodelink.MethodFilesExpect]
	if _, err := expect(t.Context(), json.RawMessage(`{"sizeBytes":"many"}`), nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a request that is not valid got %v", err)
	}
}

func TestAComputerIsBusyWhileAFileArrives(t *testing.T) {
	t.Parallel()
	executor := New(config.Node{HubURL: "http://hub", ReceiveDir: realDirectory(t)}, io.Discard, slog.New(slog.DiscardHandler))
	executor.archive = t.TempDir()
	if reason := executor.Busy(); reason != "" {
		t.Fatalf("busy before it began: %s", reason)
	}
	if err := executor.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer executor.Close()
	hub := &fakeHub{}
	hub.store("f1", "a.txt", pattern(100, 1))
	executor.deliveries.content = &limitedHub{fakeHub: hub, sends: map[string]int64{"f1": 60}}
	ctx, lose := context.WithCancel(t.Context())
	left := make(chan struct{})
	go func() {
		defer close(left)
		executor.deliveries.collectAll(ctx, hub)
	}()
	until.True(t, "the computer to be busy", func() bool { return executor.Busy() != "" && executor.Holds() != "" })
	lose()
	until.Received(t, left)
	if reason := executor.Busy(); reason != "" {
		t.Fatalf("still busy without a file: %s", reason)
	}
	if reason := executor.Holds(); reason != "" {
		t.Fatalf("an update waits without a file: %s", reason)
	}
}
