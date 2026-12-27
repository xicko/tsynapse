//go:build darwin || linux

package terminal

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAFileStopsWhenTheHubNoLongerTrustsThisComputer(t *testing.T) {
	t.Parallel()
	begun := make(chan struct{}, 1)
	silent := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		if _, err := io.Copy(io.Discard, request.Body); err == nil {
			begun <- struct{}{}
		}
		<-request.Context().Done()
	}))
	t.Cleanup(silent.Close)
	executor := New(config.Node{HubURL: silent.URL}, newTestLogger(t))
	t.Cleanup(executor.Close)
	path := filepath.Join(t.TempDir(), "report.pdf")
	if err := os.WriteFile(path, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(nodelink.FileRequest{Key: "one", Path: path, LargestBytes: 100})
	if err != nil {
		t.Fatal(err)
	}
	hub := &fakeHub{device: "hub", err: nodelink.Errorf(nodelink.CodeForbidden, "not trusted"), asked: make(chan nodelink.TerminalSync, 1)}
	if _, err := executor.Handlers(hub)[nodelink.MethodFileRequest](t.Context(), body, nil); err != nil {
		t.Fatal(err)
	}
	until.Received(t, begun)
	if busy, holds := executor.Busy(), executor.Holds(); busy != "a file is sent" || holds != busy {
		t.Fatalf("while a file is sent the computer is busy with %q and holds %q", busy, holds)
	}
	go func() { _ = executor.Run(t.Context(), hub) }()
	until.Equal(t, "what keeps the computer busy", "", executor.Busy)
}
