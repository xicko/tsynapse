//go:build unix

package ownserver

import (
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func shortFolder(t *testing.T) string {
	t.Helper()
	folder := "/tmp/tsyn-test-" + rand.Text()[:10]
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	return folder
}

func TestTheSocketLiesWhereNoOtherAccountGets(t *testing.T) {
	t.Parallel()
	for name, mode := range map[string]os.FileMode{"private": 0o700, "open to others": 0o755, "open to the group": 0o710} {
		folder := shortFolder(t)
		if err := os.Mkdir(folder, ownerOnly); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(folder, mode); err != nil {
			t.Fatal(err)
		}
		chosen, err := chooseAddress(folder, "phones")
		if err != nil {
			t.Fatal(err)
		}
		chosen.tidy()
		if isInside := filepath.Dir(chosen.path) == folder; isInside != (mode == ownerOnly) {
			t.Errorf("%s: the socket is %s", name, chosen.path)
		}
	}
	missing := shortFolder(t)
	chosen, err := chooseAddress(missing, "phones")
	if err != nil || filepath.Dir(chosen.path) != missing || !isPrivate(missing) {
		t.Fatalf("a new folder gives %+v, %v", chosen, err)
	}
	for name, folder := range map[string]string{"no folder": "", "a long path": filepath.Join(shortFolder(t), strings.Repeat("a", longestSocketPath))} {
		temporary, err := chooseAddress(folder, "phones")
		if err != nil || temporary.folder == "" || !isPrivate(filepath.Dir(temporary.path)) {
			t.Errorf("%s gives %+v, %v", name, temporary, err)
		}
		temporary.tidy()
	}
}

func listenAs(t *testing.T, left address) (asked func() string) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), left.network, left.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	services := make(chan string, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = connection.Close() }()
		service, _ := ReadAnswer(connection)
		_, _ = connection.Write([]byte("OKAY"))
		services <- service
	}()
	return func() string {
		select {
		case service := <-services:
			return service
		case <-time.After(100 * time.Millisecond):
			return ""
		}
	}
}

func TestAServerThatANodeLeftBehindIsDismissed(t *testing.T) {
	t.Parallel()
	for name, mode := range map[string]os.FileMode{"in a private folder": 0o700, "beside an open folder": 0o755} {
		folder := shortFolder(t)
		if err := os.Mkdir(folder, ownerOnly); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(folder, mode); err != nil {
			t.Fatal(err)
		}
		left, err := chooseAddress(folder, "phones")
		if err != nil || left.keep() != nil {
			t.Fatal(err)
		}
		asked := listenAs(t, left)
		NewLingering(folder, "phones", nil).DismissLeftover(t.Context())
		if service := asked(); service != "host:kill" {
			t.Errorf("%s: the server was asked for %q", name, service)
		}
		for _, path := range []string{left.path, left.folder, left.note} {
			if _, err := os.Lstat(path); path != "" && err == nil {
				t.Errorf("%s: %s stayed", name, path)
			}
		}
	}
}

func TestANoteCannotNameAServerOfSomebodyElse(t *testing.T) {
	t.Parallel()
	folder, other := shortFolder(t), shortFolder(t)
	for _, path := range []string{folder, other} {
		if err := os.Mkdir(path, ownerOnly); err != nil {
			t.Fatal(err)
		}
	}
	foreign := address{network: socketFile, path: filepath.Join(other, "adb.sock"), note: noteIn(folder, "phones")}
	if err := foreign.keep(); err != nil {
		t.Fatal(err)
	}
	asked := listenAs(t, foreign)
	NewLingering(folder, "phones", nil).DismissLeftover(t.Context())
	if _, err := os.Lstat(foreign.path); asked() != "" || err != nil {
		t.Fatalf("the server of somebody else was dismissed, %v", err)
	}
}
