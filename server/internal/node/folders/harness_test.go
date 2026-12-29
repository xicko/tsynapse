//go:build unix

package folders

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var patience = until.Patience()

func sum(content []byte) string {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:])
}

func packed(t *testing.T, pin pinned, program []byte) (pinned, []byte) {
	t.Helper()
	var archive bytes.Buffer
	plain := gzip.NewWriter(&archive)
	files := tar.NewWriter(plain)
	for name, content := range map[string][]byte{"syncthing-linux-amd64-v1/README.txt": []byte("read me"), pin.programInside(): program} {
		if err := files.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := files.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := files.Close(); err != nil {
		t.Fatal(err)
	}
	if err := plain.Close(); err != nil {
		t.Fatal(err)
	}
	pin.archiveBytes, pin.archiveSHA256 = int64(archive.Len()), sum(archive.Bytes())
	pin.programBytes, pin.programSHA256 = int64(len(program)), sum(program)
	return pin, archive.Bytes()
}

type bench struct {
	*testing.T

	keeper   *keeper
	home     string
	fetches  atomic.Int32
	stop     context.CancelFunc
	finished chan struct{}
}

func newBench(t *testing.T) *bench {
	t.Helper()
	t.Parallel()
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nexec '" + own + "' " + fakeWord + " \"$@\"\n"
	pin, archive := packed(t, pinned{version: "9.9.9", archive: "syncthing-linux-amd64-v9.9.9.tar.gz"}, []byte(script))
	b := &bench{T: t}
	server := httptest.NewServer(http.HandlerFunc(func(answer http.ResponseWriter, _ *http.Request) {
		b.fetches.Add(1)
		_, _ = answer.Write(archive)
	}))
	t.Cleanup(server.Close)
	b.settleIn(pin, source{base: server.URL, client: server.Client()})
	b.start()
	return b
}

func (b *bench) settleIn(pin pinned, from source) {
	b.Helper()
	home, err := filepath.EvalSymlinks(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	b.home = home
	b.keeper = &keeper{
		base:    filepath.Join(b.home, ".config", "folders"),
		rules:   rules{home: b.home, system: "linux"},
		pin:     pin,
		source:  from,
		network: network{ranges: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}},
		addresses: func(context.Context) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
		logger:     slog.New(slog.DiscardHandler),
		firstRetry: 20 * time.Millisecond,
		lookAgain:  20 * time.Millisecond,
		hasMark:    isMarked,
	}
	b.Cleanup(func() {
		if b.stop != nil {
			b.end()
		}
	})
}

func (b *bench) start() {
	b.Helper()
	if err := b.keeper.open(); err != nil {
		b.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	b.stop, b.finished = stop, make(chan struct{})
	go func() {
		defer close(b.finished)
		b.keeper.keep(ctx)
	}()
}

func (b *bench) end() {
	b.stop()
	until.Received(b, b.finished)
	b.keeper.close()
}

func (b *bench) folder(name string, peers ...nodelink.FolderPeer) nodelink.WantedFolder {
	return nodelink.WantedFolder{ID: uuid.NewString(), Joining: uuid.NewString(), Name: name, Path: "~/Synced/" + name, Peers: peers}
}

func (b *bench) want(folders ...nodelink.WantedFolder) {
	b.Helper()
	if err := b.keeper.want(folders); err != nil {
		b.Fatal(err)
	}
}

func (b *bench) until(what string, isSo func() bool) {
	b.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if isSo() {
			return
		}
	}
	report, _ := b.keeper.reported()
	b.Fatalf("not reached: %s. The report is %+v", what, report)
}

func (b *bench) engine() applied {
	var now applied
	content, err := os.ReadFile(filepath.Join(b.keeper.base, homeName, appliedName))
	if err == nil {
		_ = json.Unmarshal(content, &now)
	}
	return now
}

func (b *bench) engineHolds(names ...string) applied {
	b.Helper()
	var now applied
	b.until("the engine holds "+strings.Join(names, ", "), func() bool {
		now = b.engine()
		var held []string
		for _, folder := range now.Folders {
			held = append(held, folder.Label)
		}
		return now.IsReady && strings.Join(held, ",") == strings.Join(names, ",")
	})
	return now
}

func (b *bench) problemOf(folder nodelink.WantedFolder) string {
	report, _ := b.keeper.reported()
	for _, one := range report.Folders {
		if one.ID == folder.ID {
			return one.Problem
		}
	}
	return ""
}

func (b *bench) write(path, content string) {
	b.Helper()
	full := filepath.Join(b.home, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		b.Fatal(err)
	}
}

func (b *bench) has(path string) bool {
	_, err := os.Lstat(filepath.Join(b.home, path))
	return err == nil
}
