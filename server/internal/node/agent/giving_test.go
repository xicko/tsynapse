//go:build darwin || linux

package agent

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/filerequests"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type offeredUpload struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
}

func TestAFileOfAnAgentGoesToTheHubOnlyFromItsFolder(t *testing.T) {
	t.Parallel()
	offered := make(chan offeredUpload, 1)
	full := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		var upload offeredUpload
		if request.URL.Path == "/api/v1/uploads" && json.NewDecoder(request.Body).Decode(&upload) == nil {
			offered <- upload
		}
		response.WriteHeader(http.StatusInsufficientStorage)
		_, _ = io.WriteString(response, `{"detail":"there is not enough free space on the hub"}`)
	}))
	t.Cleanup(full.Close)
	b := startBench(t, func(executor *Executor) {
		executor.requests = filerequests.New(config.Node{HubURL: full.URL}, slog.New(slog.DiscardHandler), nodelink.MethodAgentFileNotSent)
	})
	folder := b.computer.Folder("app")
	secret := filepath.Join(t.TempDir(), "key.pem")
	for path, content := range map[string]string{secret: "secret", filepath.Join(folder, "report.pdf"): "report"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(secret, filepath.Join(folder, "swapped.pdf")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(folder, "out"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "out", "one.txt"), []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}

	for path, code := range map[string]nodelink.Code{
		"":            nodelink.CodeInvalid,
		"gone.pdf":    nodelink.CodeNotFound,
		"swapped.pdf": nodelink.CodeNotFound,
		secret:        nodelink.CodeNotFound,
		"out":         nodelink.CodeInvalid,
	} {
		if err := b.call(nodelink.MethodAgentFile, nodelink.AgentFileWanted{Directory: folder, Path: path}, nil); !nodelink.HasCode(err, code) {
			t.Errorf("%q was answered with %v, want %s", path, err, code)
		}
	}
	if err := b.call(nodelink.MethodAgentFile, nodelink.AgentFileWanted{Directory: filepath.Dir(secret), Path: "key.pem"}, nil); err == nil {
		t.Error("a folder that is not for agents gave a file")
	}

	var promised nodelink.FilePromised
	if err := b.call(nodelink.MethodAgentFile, nodelink.AgentFileWanted{Directory: folder, Path: "report.pdf"}, &promised); err != nil {
		t.Fatal(err)
	}
	if want := (nodelink.FilePromised{Name: "report.pdf", SizeBytes: 6}); promised != want {
		t.Errorf("the computer promised %+v, want %+v", promised, want)
	}
	if upload := <-offered; upload != (offeredUpload{Name: "report.pdf", SizeBytes: 6}) {
		t.Errorf("the hub was offered %+v", upload)
	}
	until.Equal(t, "what keeps the computer busy", "", b.executor.Holds)
}
