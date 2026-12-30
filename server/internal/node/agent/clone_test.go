//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAProjectIsClonedOnlyWhereItMayBe(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	root, outside := b.computer.Root, t.TempDir()
	shop := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	for _, asked := range []struct{ address, folder, says string }{
		{"127.0.0.1/acme/garden", filepath.Join(outside, "garden"), "outside the folders where agents may work"},
		{"127.0.0.1/acme/garden", filepath.Join(root, ".ssh", "garden"), "cannot be called"},
		{"127.0.0.1/acme/garden", shop, "already"},
		{"127.0.0.1/acme/garden", filepath.Join(shop, "garden"), "would lie in the repository"},
		{"ann:secret@127.0.0.1/acme/garden", filepath.Join(root, "garden"), "is not the address of a repository"},
		{"127.0.0.1/acme/garden", filepath.Join(root, "work", "garden"), "127.0.0.1"},
	} {
		err := b.call(nodelink.MethodAgentClone, nodelink.AgentClone{Address: asked.address, Folder: asked.folder}, nil)
		if err == nil || !strings.Contains(err.Error(), asked.says) {
			t.Errorf("%s into %s says %v, want %q", asked.address, asked.folder, err, asked.says)
		}
	}
	if left, err := os.ReadDir(filepath.Join(root, "work")); err != nil || len(left) != 0 {
		t.Fatalf("a failed clone leaves %v, %v", left, err)
	}
	if text, err := os.ReadFile(filepath.Join(shop, "a.txt")); err != nil || string(text) != "one\n" {
		t.Fatalf("the other repository has %q, %v", text, err)
	}
}
