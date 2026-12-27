package node

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var patience = until.Patience()

type watchingExecutor struct {
	started chan struct{}
	ended   chan struct{}
}

func (e watchingExecutor) Capability() nodelink.Capability {
	return nodelink.CapabilityNotifications
}
func (e watchingExecutor) Available(context.Context) error             { return nil }
func (e watchingExecutor) Handlers(Caller) map[string]nodelink.Handler { return nil }
func (e watchingExecutor) Run(ctx context.Context, _ Caller) error     { <-ctx.Done(); return nil }

func (e watchingExecutor) Watch(ctx context.Context) {
	close(e.started)
	<-ctx.Done()
	<-time.After(50 * time.Millisecond)
	close(e.ended)
}

func TestWatchesWithoutAHubAndWaitsForTheEnd(t *testing.T) {
	t.Parallel()
	executor := watchingExecutor{started: make(chan struct{}), ended: make(chan struct{})}
	settings := config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"notifications"}}
	running, err := New(t.Context(), settings, []Executor{executor}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- running.Run(ctx) }()
	select {
	case <-executor.started:
	case <-time.After(patience):
		t.Fatal("nothing watches while the hub is away")
	}
	stop()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(patience):
		t.Fatal("the node does not stop")
	}
	select {
	case <-executor.ended:
	default:
		t.Fatal("the node stopped before its watcher")
	}
}

func TestACapabilityThatIsNotSwitchedOnDoesNotWatch(t *testing.T) {
	t.Parallel()
	executor := watchingExecutor{started: make(chan struct{}), ended: make(chan struct{})}
	settings := config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"battery", "wake"}}
	running, err := New(t.Context(), settings, []Executor{executor}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer stop()
	if err := running.Run(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-executor.started:
		t.Fatal("notifications are read although nobody switched that on")
	default:
	}
}
