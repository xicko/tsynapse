//go:build unix

package folders

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/release"
)

func TestOnlyTheKnownProgramIsKept(t *testing.T) {
	t.Parallel()
	known, archive := packed(t, pinned{version: "2.0.0", archive: "syncthing-linux-amd64-v2.0.0.tar.gz"}, []byte("the program"))
	otherArchive, otherProgram := known, known
	otherArchive.archiveSHA256, otherProgram.programSHA256 = sum([]byte("a")), sum([]byte("b"))
	for name, test := range map[string]struct {
		pin  pinned
		want error
	}{"the known one": {known, nil}, "another archive": {otherArchive, errOtherArchive}, "another program in it": {otherProgram, errOtherArchive}} {
		fetches := 0
		server := httptest.NewServer(http.HandlerFunc(func(answer http.ResponseWriter, request *http.Request) {
			fetches++
			if request.URL.Path != "/v2.0.0/"+known.archive {
				answer.WriteHeader(http.StatusNotFound)
			}
			_, _ = answer.Write(archive)
		}))
		folder := t.TempDir()
		if err := os.WriteFile(filepath.Join(folder, "syncthing-1.0.0"), []byte("older"), 0o700); err != nil {
			t.Fatal(err)
		}
		from := source{base: server.URL, client: server.Client()}
		path, err := from.program(t.Context(), test.pin, folder)
		if !errors.Is(err, test.want) {
			t.Fatalf("%s: %v", name, err)
		}
		left, _ := filepath.Glob(filepath.Join(folder, "*"))
		if test.want != nil {
			if len(left) != 1 || filepath.Base(left[0]) != "syncthing-1.0.0" {
				t.Fatalf("%s left %v", name, left)
			}
			server.Close()
			continue
		}
		if again, err := from.program(t.Context(), test.pin, folder); err != nil || again != path || fetches != 1 || len(left) != 1 {
			t.Fatalf("%s: %s, %v, fetched %d times, left %v", name, again, err, fetches, left)
		}
		if err := os.WriteFile(path, []byte("changed"), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := from.program(t.Context(), test.pin, folder); err != nil || fetches != 2 {
			t.Fatalf("a changed program is not replaced: %v, fetched %d times", err, fetches)
		}
		server.Close()
	}
}

func TestADownloadStaysEncrypted(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.RedirectHandler("http://127.0.0.1:1/syncthing", http.StatusFound))
	t.Cleanup(server.Close)
	from := github()
	from.base = server.URL
	if _, err := from.fetch(t.Context(), pins["linux/amd64"]); err == nil || errors.Is(err, errOtherArchive) {
		t.Fatalf("a plain connection was followed: %v", err)
	}
}

func TestMacOS12GetsTheVersionThatRunsThere(t *testing.T) {
	t.Parallel()
	for _, arch := range []string{"amd64", "arm64"} {
		older, err := pinFor(release.System{OS: "darwin", Arch: arch, MacOS: 12})
		if err != nil || older.version != lastForMacOS || !older.onlyCallsOut {
			t.Fatalf("macOS 12 on %s gets %+v, %v", arch, older, err)
		}
		newer, err := pinFor(release.System{OS: "darwin", Arch: arch, MacOS: 13})
		if err != nil || newer.version != newest || newer.onlyCallsOut {
			t.Fatalf("macOS 13 on %s gets %+v, %v", arch, newer, err)
		}
	}
	if _, err := pinFor(release.System{OS: "plan9", Arch: "amd64"}); err == nil {
		t.Fatal("a system without Syncthing gets one")
	}
}
