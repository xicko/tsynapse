//go:build unix

package explorer

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) named(method, placeID, path, name string) (nodelink.ExplorerEntry, error) {
	b.Helper()
	return ask[nodelink.ExplorerEntry](b, method, nodelink.ExplorerNamed{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: placeID, Path: path}, Name: name})
}

func TestAServerGetsFoldersAndNames(t *testing.T) {
	t.Parallel()
	all := map[string]func(b *bench, folder string) nodelink.ExplorerServer{
		"sftp": func(b *bench, folder string) nodelink.ExplorerServer {
			return b.attic(serverstest.ServeSFTP(b.T, folder))
		},
	}
	maps.Copy(all, otherServers)
	for name, serve := range all {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("far/plain/a b.txt", "far/taken.txt", "far/dir/x", "far/own/node.env")
			place := b.keep(serve(b, filepath.Join(b.home, "far"))).ID
			if made, err := b.named(nodelink.MethodExplorerMakeFolder, place, "plain", "50% ä"); err != nil || made.Name != "50% ä" || made.Kind != kindFolder {
				t.Errorf("the new folder is %+v, %v", made, err)
			}
			if made, err := b.named(nodelink.MethodExplorerRename, place, "plain/a b.txt", "c#1.txt"); err != nil || made.Name != "c#1.txt" || made.Kind != kindFile {
				t.Errorf("the file with a new name is %+v, %v", made, err)
			}
			if made, err := b.named(nodelink.MethodExplorerRename, place, "plain", "Plain"); err != nil || made.Name != "Plain" || made.Kind != kindFolder {
				t.Errorf("the folder with a new name is %+v, %v", made, err)
			}
			if details, err := os.Stat(filepath.Join(b.home, "far/Plain/50% ä")); err != nil || !details.IsDir() || b.content("far/Plain/c#1.txt") != "far/plain/a b.txt" {
				t.Errorf("on the disk is %v, %v", details, err)
			}
			for _, wrong := range []struct {
				method, path, name string
				code               nodelink.Code
			}{
				{nodelink.MethodExplorerMakeFolder, "", "taken.txt", nodelink.CodeExplorerExists},
				{nodelink.MethodExplorerMakeFolder, "", "dir", nodelink.CodeExplorerExists},
				{nodelink.MethodExplorerMakeFolder, "missing", "new", nodelink.CodeExplorerMissing},
				{nodelink.MethodExplorerMakeFolder, "own", "new", nodelink.CodeExplorerDenied},
				{nodelink.MethodExplorerMakeFolder, "", ".tsynapse-release", nodelink.CodeExplorerBadName},
				{nodelink.MethodExplorerRename, "taken.txt", "dir", nodelink.CodeExplorerExists},
				{nodelink.MethodExplorerRename, "dir", "taken.txt", nodelink.CodeExplorerExists},
				{nodelink.MethodExplorerRename, "taken.txt", "node.env", nodelink.CodeExplorerBadName},
				{nodelink.MethodExplorerRename, "taken.txt", "../out", nodelink.CodeExplorerBadName},
				{nodelink.MethodExplorerRename, "own/node.env", "b", nodelink.CodeExplorerDenied},
				{nodelink.MethodExplorerRename, "own", "b", nodelink.CodeExplorerDenied},
				{nodelink.MethodExplorerRename, "", "b", nodelink.CodeExplorerBadName},
				{nodelink.MethodExplorerRename, "missing", "b", nodelink.CodeExplorerMissing},
			} {
				_, err := b.named(wrong.method, place, wrong.path, wrong.name)
				b.wantRefused(wrong.method+" "+wrong.path+" "+wrong.name, err, wrong.code)
			}
			if b.content("far/taken.txt") != "far/taken.txt" || b.content("far/dir/x") != "far/dir/x" {
				t.Error("a file was replaced")
			}
		})
	}
}

func TestAServerThatIsThisComputerKeepsTheFolderOfTsynapse(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write(".config/tsynapse/a.txt")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, "/"))).ID
	own := b.executor.computer.own
	b.executor.computer.kept = []string{own}
	inside, err := filepath.Rel("/", filepath.Dir(own))
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.named(nodelink.MethodExplorerRename, place, inside, "elsewhere")
	b.wantRefused("the folder above", err, nodelink.CodeExplorerDenied)
	if _, err := os.Stat(own); err != nil {
		t.Error(err)
	}
}
