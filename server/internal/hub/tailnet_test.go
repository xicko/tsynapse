package hub

import (
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
)

func TestTheConfiguredTailscaleSocketIsTheOneAsked(t *testing.T) {
	folder, err := os.MkdirTemp("/tmp", "tsyn")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	socket := filepath.Join(folder, "tailscaled.sock")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, `{"BackendState":"TheConfiguredOne"}`)
	})}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })

	status, err := tailnetClient(config.Hub{TailscaleSocket: socket}).Status(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if status.BackendState != "TheConfiguredOne" {
		t.Fatalf("another tailscale answered: %s", status.BackendState)
	}
}
