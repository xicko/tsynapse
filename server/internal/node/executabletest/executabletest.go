package executabletest

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func WriteFile(path string, content []byte, mode os.FileMode) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	return os.WriteFile(path, content, mode)
}

func Link(t testing.TB, inModule, path string) {
	t.Helper()
	folder, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for !isModule(folder) {
		above := filepath.Dir(folder)
		if above == folder {
			t.Fatalf("no module holds the folder of this test, so %s is not found", inModule)
		}
		folder = above
	}
	if err := os.Symlink(filepath.Join(folder, filepath.FromSlash(inModule)), path); err != nil {
		t.Fatal(err)
	}
}

func isModule(folder string) bool {
	_, err := os.Stat(filepath.Join(folder, "go.mod"))
	return err == nil
}
