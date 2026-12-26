//go:build unix

package ownserver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheSocketLiesWhereNoOtherAccountGets(t *testing.T) {
	t.Parallel()
	for name, mode := range map[string]os.FileMode{"private": 0o700, "open to others": 0o755, "open to the group": 0o710} {
		folder := filepath.Join(t.TempDir(), "tsynapse")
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
	missing := filepath.Join(t.TempDir(), "tsynapse")
	chosen, err := chooseAddress(missing, "phones")
	if err != nil || filepath.Dir(chosen.path) != missing || !isPrivate(missing) {
		t.Fatalf("a new folder gives %+v, %v", chosen, err)
	}
	temporary, err := chooseAddress("", "phones")
	if err != nil || !isPrivate(filepath.Dir(temporary.path)) {
		t.Fatalf("a temporary folder gives %+v, %v", temporary, err)
	}
	(&Server{address: temporary}).tidy()
}
