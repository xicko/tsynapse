//go:build unix

package ownserver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shortFolder(t *testing.T) string {
	t.Helper()
	folder, err := os.MkdirTemp("/tmp", "tsyn-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	return filepath.Join(folder, "tsynapse")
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
		(&Server{address: chosen}).tidy()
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
		(&Server{address: temporary}).tidy()
	}
}
