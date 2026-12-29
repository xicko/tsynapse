//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) makes(folder string, repository bool) (string, error) {
	b.t.Helper()
	var made nodelink.AgentFolderMade
	err := b.call(nodelink.MethodAgentMakeFolder, nodelink.AgentNewFolder{Folder: folder, Repository: repository}, &made)
	return made.Folder, err
}

func TestANewFolderIsMadeWithARepository(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	root := b.computer.Root
	b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	var before, after nodelink.AgentFolders
	if err := b.call(nodelink.MethodAgentFolders, struct{}{}, &before); err != nil {
		t.Fatal(err)
	}
	garden, notes := filepath.Join(root, "Миний цэцэрлэг"), filepath.Join(root, "notes")
	for folder, repository := range map[string]bool{garden: true, notes: false} {
		if made, err := b.makes(folder, repository); err != nil || made != folder {
			t.Fatalf("made %q, %v", made, err)
		}
	}
	places := b.places(garden, notes)
	if places[garden].Kind != nodelink.PlaceRepository || places[garden].Main != garden || places[notes].Kind != nodelink.PlaceFolder {
		t.Fatalf("the new folders are %+v", places)
	}
	if err := b.call(nodelink.MethodAgentFolders, struct{}{}, &after); err != nil || len(after.Folders) != len(before.Folders)+1 {
		t.Fatalf("the folders are %+v, %v", after, err)
	}
	b.waitForState(b.start(b.request(claudeName, garden, "say hi")), stateIdle)
}

func TestANewFolderIsMadeOnlyWhereItMayBe(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	root, outside := b.computer.Root, t.TempDir()
	shop := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	kept := filepath.Join(b.computer.Folder("notes"), "kept.txt")
	if err := os.WriteFile(kept, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"away": outside, "dangling": filepath.Join(outside, "later")} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	for folder, says := range map[string]string{
		filepath.Join(outside, "new"):      "outside the folders where agents may work",
		filepath.Join(root, "away", "new"): "outside the folders where agents may work",
		root + "/../new":                   "not an absolute path",
		"new":                              "not an absolute path",
		filepath.Join(root, "a", "b"):      "there is no folder",
		filepath.Join(root, "notes"):       "already",
		kept:                               "already",
		filepath.Join(root, "dangling"):    "already",
		filepath.Join(shop, "new"):         "would lie in the repository",
		filepath.Join(shop, ".git", "new"): "hidden folder",
		filepath.Join(root, ".ssh"):        "cannot be called",
		filepath.Join(root, "a\nb"):        "cannot be called",
		filepath.Join(root, "a:b"):         "cannot be called",
		filepath.Join(root, "dot."):        "cannot be called",
	} {
		if made, err := b.makes(folder, true); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%q gives %q, %v, want %q", folder, made, err, says)
		}
	}
	if left, err := os.ReadDir(outside); err != nil || len(left) != 0 {
		t.Fatalf("outside is %v, %v", left, err)
	}
	if text, err := os.ReadFile(kept); err != nil || string(text) != "mine" {
		t.Fatalf("the file has %q, %v", text, err)
	}
}
