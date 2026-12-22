//go:build unix

package adb

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func linkTo(t *testing.T, executor *Executor) *nodelink.Peer {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	hubs := make(chan *nodelink.Peer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		hub := nodelink.NewPeer(connection, "h", nil, logger)
		hubs <- hub
		_ = hub.Run(request.Context())
	}))
	t.Cleanup(server.Close)
	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	node := nodelink.NewPeer(connection, "n", executor.Handlers(nil), logger)
	ctx, unlink := context.WithCancel(t.Context())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = node.Run(ctx)
	}()
	t.Cleanup(func() {
		unlink()
		<-finished
	})
	return <-hubs
}

func TestLongOutputIsTruncatedAndCrossesTheLink(t *testing.T) {
	t.Parallel()
	hub := linkTo(t, newExecutor(adbtest.New(t).Path))
	for _, test := range []struct {
		name      string
		script    string
		length    int
		truncated bool
	}{
		{"short", "printf ok", 2, false},
		{"at the limit", "head -c 1048576 /dev/zero | tr '\\0' a", maxOutputBytes, false},
		{"one byte more", "head -c 1048577 /dev/zero | tr '\\0' a", maxOutputBytes, true},
		{"long", "head -c 3000000 /dev/zero | tr '\\0' a", maxOutputBytes, true},
		{"control bytes", "head -c 3000000 /dev/zero", maxEncodedBytes / escapedBytes, true},
		{"angle brackets", "head -c 3000000 /dev/zero | tr '\\0' '<'", maxEncodedBytes / escapedBytes, true},
		{"random bytes", "head -c 3000000 /dev/urandom", 0, true},
	} {
		var result nodelink.ADBResult
		request := nodelink.ADBRun{Serial: phoneSerial, Arguments: []string{"shell", test.script}}
		if err := hub.Call(t.Context(), nodelink.MethodADBRun, request, &result); err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		if result.ExitCode != 0 || result.Truncated != test.truncated || !utf8.ValidString(result.Output) {
			t.Errorf("%s: exit %d, truncated %v", test.name, result.ExitCode, result.Truncated)
		}
		if length := len(result.Output); length == 0 || length > maxOutputBytes || test.length != 0 && length != test.length {
			t.Errorf("%s: %d bytes, want %d", test.name, length, test.length)
		}
	}
}
