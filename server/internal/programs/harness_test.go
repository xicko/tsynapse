package programs

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

const hubDevice = "nHUB1CNTRL"

const recorder = `#!/bin/sh
{
  echo "$PROGRAM_NAME"
  for argument in "$@"; do printf '%s\n' "$argument"; done
} >"$HOME/ran"
exit "${PROGRAM_STATUS:-0}"
`

func program(system, arch, minimum, suffix string) Program {
	return Program{Name: "tsyn-" + system + "-" + arch + suffix, OS: system, Arch: arch, MinimumSystem: minimum}
}

func everyProgram() []Program {
	return []Program{
		program("darwin", "amd64", "13.0", ""),
		program("darwin", "amd64", "12.0", "-macos12"),
		program("darwin", "arm64", "12.0", "-macos12"),
		program("darwin", "arm64", "13.0", ""),
		program("linux", "amd64", "", ""),
		program("linux", "arm64", "", ""),
		program("windows", "amd64", "", ".exe"),
	}
}

func contentOf(name string) []byte {
	if strings.HasSuffix(name, ".app.tar.gz") {
		return packedApp(name)
	}
	if strings.HasSuffix(name, "-setup.exe") {
		return []byte("#!/bin/sh\nmkdir -p \"$LOCALAPPDATA/tsynapse\"\necho \"$@\" >\"$LOCALAPPDATA/tsynapse/tsynapse.exe\"\nmkdir -p \"$HOME/Desktop\"\necho new >\"$HOME/Desktop/tsynapse.lnk\"\n")
	}
	return []byte("#!/bin/sh\nPROGRAM_NAME=" + name + "\n" + recorder[len("#!/bin/sh\n"):])
}

func packedApp(name string) []byte {
	var packed bytes.Buffer
	squeezed := gzip.NewWriter(&packed)
	archive := tar.NewWriter(squeezed)
	steps := []error{
		archive.WriteHeader(&tar.Header{Name: "tsynapse.app/", Typeflag: tar.TypeDir, Mode: 0o755}),
		archive.WriteHeader(&tar.Header{Name: "tsynapse.app/name", Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(name))}),
	}
	_, written := archive.Write([]byte(name))
	if err := errors.Join(append(steps, written, archive.Close(), squeezed.Close())...); err != nil {
		panic(err)
	}
	return packed.Bytes()
}

func releaseOf(t *testing.T, programs []Program) string {
	t.Helper()
	directory, _ := signedReleaseOf(t, programs)
	return directory
}

func signedReleaseOf(t *testing.T, programs []Program) (directory string, described manifest) {
	t.Helper()
	directory = t.TempDir()
	for index := range programs {
		content := contentOf(programs[index].Name)
		sum := sha256.Sum256(content)
		programs[index].SHA256 = hex.EncodeToString(sum[:])
		programs[index].SizeBytes = int64(len(content))
		write(t, filepath.Join(directory, programs[index].Name), content, 0o644)
	}
	described = signed(t, releasetest.NewKey(t), programs)
	writeManifest(t, directory, described)
	return directory, described
}

func signed(t *testing.T, key releasetest.Key, programs []Program) manifest {
	t.Helper()
	statement := release.Release{Version: "1.2.3", BuiltAt: 1_766_534_400}
	for _, program := range programs {
		statement.Programs = append(statement.Programs, release.Program(program))
	}
	return manifest{Version: statement.Version, Programs: programs, PublicKey: key.Public, Signed: key.Sign(t, statement)}
}

func writeManifest(t *testing.T, directory string, described manifest) {
	t.Helper()
	encoded, err := json.Marshal(described)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(directory, manifestName), encoded, 0o644)
}

func write(t *testing.T, path string, content []byte, mode os.FileMode) {
	t.Helper()
	if err := executabletest.WriteFile(path, content, mode); err != nil {
		t.Fatal(err)
	}
}

func checksumOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func serveFrom(t *testing.T, directory string) http.Handler {
	t.Helper()
	return serveKept(t, directory, "")
}

func serveKept(t *testing.T, directory, kept string) http.Handler {
	t.Helper()
	service := New(core.Dependencies{
		Config:  config.Hub{ProgramsDir: directory, MacAppsDir: kept},
		Tailnet: &coretest.Tailnet{Value: &ipnstate.Status{Self: &ipnstate.PeerStatus{ID: hubDevice, TailscaleIPs: []netip.Addr{netip.MustParseAddr("fd7a:115c:a1e0::1"), netip.MustParseAddr("100.64.0.1")}}}},
		Logger:  slog.New(slog.DiscardHandler),
	})
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: coretest.Caller},
		Policy:       identity.Policy{Logins: []string{coretest.Caller.Login}},
		AllowedHosts: []string{"127.0.0.1", "hub.example.ts.net", "fd7a:115c:a1e0::1"},
		Modules:      []core.Module{service},
	})
	return handler
}

func get(t *testing.T, handler http.Handler, host, path string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, httpx.BasePath+path, nil)
	request.Host = host
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
