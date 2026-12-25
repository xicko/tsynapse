//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) places(folders ...string) map[string]nodelink.AgentPlace {
	b.t.Helper()
	var answer nodelink.AgentPlaces
	if err := b.call(nodelink.MethodAgentPlaces, nodelink.AgentPlacesAsk{Folders: folders}, &answer); err != nil {
		b.t.Fatal(err)
	}
	found := map[string]nodelink.AgentPlace{}
	for _, place := range answer.Places {
		found[place.Folder] = place
	}
	return found
}

func TestANodeTellsWhatAFolderBelongsTo(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	root := b.computer.Root
	shop := b.computer.Repository("shop", map[string]string{"web/a.txt": "one\n"})
	b.computer.Git(shop, "remote", "add", "origin", "https://me:secret@example.com/me/shop.git")
	lonely := b.computer.Repository("group/lonely", map[string]string{"a.txt": "one\n"})
	notes := b.computer.Folder("notes")
	removed := filepath.Join(shop, ".worktrees", "fix")
	b.computer.Git(shop, "worktree", "add", "-q", "-b", "fix", removed)
	b.computer.Git(shop, "worktree", "remove", removed)
	outside := t.TempDir()

	repository := func(folder, main, remote string) nodelink.AgentPlace {
		return nodelink.AgentPlace{Folder: folder, Kind: nodelink.PlaceRepository, Main: main, Remote: remote}
	}
	want := map[string]nodelink.AgentPlace{}
	for _, place := range []nodelink.AgentPlace{
		repository(shop, shop, "example.com/me/shop"),
		repository(filepath.Join(shop, "web"), shop, "example.com/me/shop"),
		repository(removed, shop, "example.com/me/shop"),
		repository(lonely, lonely, ""),
		{Folder: notes, Kind: nodelink.PlaceFolder, Main: notes},
		{Folder: root, Kind: nodelink.PlaceSeveral},
		{Folder: filepath.Join(root, "group"), Kind: nodelink.PlaceSeveral},
		{Folder: filepath.Join(root, "long", "gone"), Kind: nodelink.PlaceGone},
		{Folder: filepath.Join(outside, "gone"), Kind: nodelink.PlaceGone},
	} {
		want[place.Folder] = place
	}
	asked := []string{outside}
	for folder := range want {
		asked = append(asked, folder)
	}
	if got := b.places(asked...); !reflect.DeepEqual(got, want) {
		t.Fatalf("the node told\n%+v\nwant\n%+v", got, want)
	}
	if _, err := os.Stat(removed); !os.IsNotExist(err) {
		t.Fatalf("looking made a folder: %v", err)
	}
}

func TestTooManyFoldersAreRefused(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	err := b.call(nodelink.MethodAgentPlaces, nodelink.AgentPlacesAsk{Folders: make([]string, nodelink.MostAgentPlaces+1)}, nil)
	if !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("the node answered %v", err)
	}
}
