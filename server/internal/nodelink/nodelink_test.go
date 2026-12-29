package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/until"
)

func connect(t *testing.T, hubHandlers, nodeHandlers map[string]Handler) (*Peer, *Peer) {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	hubPeers := make(chan *Peer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		peer := NewPeer(connection, "h", hubHandlers, logger)
		hubPeers <- peer
		_ = peer.Run(request.Context())
	}))
	t.Cleanup(server.Close)

	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	node := NewPeer(connection, "n", nodeHandlers, logger)
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = node.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		until.Received(t, finished)
	})
	return until.Received(t, hubPeers), node
}

func TestCallsWorkInBothDirections(t *testing.T) {
	echo := func(_ context.Context, body json.RawMessage, _ *Stream) (any, error) { return body, nil }
	hub, node := connect(t, map[string]Handler{"hub.echo": echo}, map[string]Handler{"node.echo": echo})

	var got WakeSend
	if err := hub.Call(t.Context(), "node.echo", WakeSend{MACAddress: "a"}, &got); err != nil || got.MACAddress != "a" {
		t.Fatalf("hub call = %+v, %v", got, err)
	}
	if err := node.Call(t.Context(), "hub.echo", WakeSend{MACAddress: "b"}, &got); err != nil || got.MACAddress != "b" {
		t.Fatalf("node call = %+v, %v", got, err)
	}
}

func TestErrorsKeepTheirCodeAndHideInternals(t *testing.T) {
	hub, _ := connect(t, nil, map[string]Handler{
		"known":   func(context.Context, json.RawMessage, *Stream) (any, error) { return nil, Errorf(CodeNotFound, "gone") },
		"unknown": func(context.Context, json.RawMessage, *Stream) (any, error) { return nil, errors.New("secret path") },
	})
	if err := hub.Call(t.Context(), "known", nil, nil); !HasCode(err, CodeNotFound) {
		t.Fatalf("error = %v, want not_found", err)
	}
	if err := hub.Call(t.Context(), "unknown", nil, nil); !HasCode(err, CodeInternal) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error = %v, want a bare internal error", err)
	}
	if err := hub.Call(t.Context(), "missing", nil, nil); !HasCode(err, CodeUnknownMethod) {
		t.Fatalf("error = %v, want unknown_method", err)
	}
}

func TestStreamCarriesDataBothWays(t *testing.T) {
	hub, _ := connect(t, nil, map[string]Handler{
		"double": func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
			for range 3 {
				var value int
				if err := stream.Receive(ctx, &value); err != nil {
					return nil, err
				}
				if err := stream.Send(ctx, value*2); err != nil {
					return nil, err
				}
			}
			return "done", nil
		},
	})
	stream, err := hub.Open(t.Context(), "double", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for value := range 3 {
		var doubled int
		if err := stream.Send(t.Context(), value); err != nil {
			t.Fatal(err)
		}
		if err := stream.Receive(t.Context(), &doubled); err != nil || doubled != value*2 {
			t.Fatalf("received %d, %v", doubled, err)
		}
	}
	var result string
	if err := stream.Result(t.Context(), &result); err != nil || result != "done" {
		t.Fatalf("result = %q, %v", result, err)
	}
}

func TestClosingAStreamCancelsTheHandler(t *testing.T) {
	cancelled := make(chan struct{})
	hub, _ := connect(t, nil, map[string]Handler{
		"wait": func(ctx context.Context, _ json.RawMessage, _ *Stream) (any, error) {
			<-ctx.Done()
			close(cancelled)
			return nil, ctx.Err()
		},
	})
	stream, err := hub.Open(t.Context(), "wait", nil)
	if err != nil {
		t.Fatal(err)
	}
	stream.Close()
	select {
	case <-cancelled:
	case <-time.After(patience):
		t.Fatal("the handler was not cancelled")
	}
}

func TestDisconnectFailsPendingCalls(t *testing.T) {
	started := make(chan struct{})
	hub, node := connect(t, nil, map[string]Handler{
		"wait": func(ctx context.Context, _ json.RawMessage, _ *Stream) (any, error) {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	})
	failed := make(chan error, 1)
	go func() { failed <- hub.Call(t.Context(), "wait", nil, nil) }()
	until.Received(t, started)
	_ = node.connection.CloseNow()
	if err := until.Received(t, failed); !errors.Is(err, ErrDisconnected) {
		t.Fatalf("error = %v, want ErrDisconnected", err)
	}
}

func TestRegistryFindsCapableNodes(t *testing.T) {
	registry := NewRegistry()
	first := registry.Add("n1", []Capability{CapabilityWake}, &Peer{})
	registry.Add("n2", []Capability{CapabilityADB}, &Peer{})
	if got := registry.WithCapability(CapabilityWake); len(got) != 1 || got[0] != "n1" {
		t.Fatalf("WithCapability() = %v", got)
	}
	if !registry.Remove(first) || registry.Remove(first) {
		t.Fatal("a link is removed exactly once")
	}
	if err := registry.Call(t.Context(), "n1", "x", nil, nil); !errors.Is(err, ErrDisconnected) || !errors.Is(err, ErrNeverSent) {
		t.Fatalf("error = %v, want ErrNeverSent", err)
	}
}

func TestACallerWhoLeftDoesNotCloseTheLink(t *testing.T) {
	echo := func(_ context.Context, body json.RawMessage, _ *Stream) (any, error) { return body, nil }
	hub, _ := connect(t, nil, map[string]Handler{"echo": echo})

	gone, leave := context.WithCancel(t.Context())
	leave()
	if err := hub.Call(gone, "echo", "a", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	for range 200 {
		leaving, leave := context.WithCancel(t.Context())
		go leave()
		_ = hub.Call(leaving, "echo", strings.Repeat("a", 64<<10), nil)
	}
	if err := hub.Call(t.Context(), "echo", "b", nil); err != nil {
		t.Fatalf("the link closed: %v", err)
	}
}
