//go:build darwin || linux

package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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

	if err := syscall.Mkfifo(filepath.Join(folder, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, reason := range map[string]string{"out": "it is a folder", "pipe": "it is not a normal file"} {
		err := b.call(nodelink.MethodAgentFile, nodelink.AgentFileWanted{Directory: folder, Path: path}, nil)
		if err == nil || !strings.HasSuffix(err.Error(), "because "+reason) {
			t.Errorf("%q was answered with %v, want %q", path, err, reason)
		}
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

	hashOf := func(content string) string {
		sum := sha256.Sum256([]byte(content))
		return hex.EncodeToString(sum[:])
	}
	for _, one := range []struct {
		known  []string
		bytes  int64
		same   string
		isSent bool
	}{
		{nil, 0, "", true},
		{[]string{hashOf("report")}, 7, "", true},
		{[]string{hashOf("rep0rt")}, 6, "", true},
		{[]string{hashOf("rep0rt"), hashOf("report")}, 6, hashOf("report"), false},
	} {
		var given nodelink.AgentFileGiven
		if err := b.call(nodelink.MethodAgentFile, nodelink.AgentFileWanted{Directory: folder, Path: "report.pdf", KnownBytes: one.bytes, KnownSha256: one.known}, &given); err != nil {
			t.Fatal(err)
		}
		if want := (nodelink.AgentFileGiven{Name: "report.pdf", SizeBytes: 6, KnownSha256: one.same}); given != want {
			t.Errorf("the computer answered %+v, want %+v", given, want)
		}
		if one.isSent {
			if upload := <-offered; upload != (offeredUpload{Name: "report.pdf", SizeBytes: 6}) {
				t.Errorf("the hub was offered %+v", upload)
			}
		} else if holds := b.executor.Holds(); holds != "" {
			t.Errorf("a file that the hub has is sent again: %s", holds)
		}
		until.Equal(t, "what keeps the computer busy", "", b.executor.Holds)
	}
}
