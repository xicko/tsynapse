//go:build unix

package adb

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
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
		until.Received(t, finished)
	})
	return until.Received(t, hubs)
}

func TestLongOutputIsTruncatedAndCrossesTheLink(t *testing.T) {
	t.Parallel()
	hub := linkTo(t, newExecutor(t, adbtest.New(t).Path))
	for _, test := range []struct {
		name      string
		script    string
		length    int
		truncated bool
	}{
		{"short", "printf ok", 2, false},
		{"at the limit", "head -c 1048576 /dev/zero | tr '\\0' a", maxOutputBytes, false},
		{"one byte more", "head -c 1048577 /dev/zero | tr '\\0' a", 0, true},
		{"long", "head -c 3000000 /dev/zero | tr '\\0' a", 0, true},
		{"control bytes", "head -c 3000000 /dev/zero", 0, true},
		{"angle brackets", "head -c 3000000 /dev/zero | tr '\\0' '<'", 0, true},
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

func TestLongOutputKeepsItsStartAndItsEnd(t *testing.T) {
	t.Parallel()
	const line = "0000000 häufig ✓\n"
	output := &cappedOutput{}
	const lines = 200_000
	for index := range lines {
		number := strconv.Itoa(index)
		if _, err := output.Write([]byte(strings.Repeat("0", 7-len(number)) + number + line[7:])); err != nil {
			t.Fatal(err)
		}
	}
	text, truncated := output.text()
	if !truncated || !utf8.ValidString(text) || len(text) > maxOutputBytes || len(text) < maxOutputBytes-2*len(line)-noteBytes {
		t.Fatalf("truncated = %v, %d bytes", truncated, len(text))
	}
	if !strings.HasPrefix(text, "0000000 ") || !strings.HasSuffix(text, "0199999 häufig ✓\n") {
		t.Fatalf("the text goes from %q to %q", text[:20], text[len(text)-20:])
	}
	head, tail, cut := strings.Cut(text, "[… ")
	_, tail, _ = strings.Cut(tail, "…]\n")
	if !cut || len(head) > headBytes || len(head) < headBytes-len(line) || len(head)%len(line) != 0 || len(tail)%len(line) != 0 {
		t.Fatalf("the start has %d bytes and the end %d, want whole lines", len(head), len(tail))
	}
	if missing := strconv.Itoa(lines*len(line) - len(head) - len(tail)); !strings.Contains(text, "[… "+missing+" bytes are left out here …]") {
		t.Fatalf("the text does not say that %s bytes are missing", missing)
	}
}
