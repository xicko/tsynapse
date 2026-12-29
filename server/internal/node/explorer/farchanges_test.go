//go:build unix

package explorer

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) named(method, placeID, path, name string) (nodelink.ExplorerEntry, error) {
	b.Helper()
	return ask[nodelink.ExplorerEntry](b, method, nodelink.ExplorerNamed{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: placeID, Path: path}, Name: name})
}

func TestAServerGetsFoldersAndNames(t *testing.T) {
	t.Parallel()
	for name, serve := range everyServer() {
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

type sameInAnyCase struct {
	servers.Session

	names   []string
	refuses string
}

func (s *sameInAnyCase) find(full string) int {
	return slices.IndexFunc(s.names, func(name string) bool { return strings.EqualFold(name, path.Base(full)) })
}

func (s *sameInAnyCase) Look(full string) (fs.FileInfo, error) {
	if s.find(full) < 0 {
		return nil, fs.ErrNotExist
	}
	return nil, nil
}

func (s *sameInAnyCase) Rename(from, to string) error {
	if s.find(to) >= 0 || path.Base(to) == s.refuses {
		return fs.ErrExist
	}
	s.names[s.find(from)] = path.Base(to)
	return nil
}

func TestAServerThatSeesNoCapitalsGetsThem(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		to, refuses string
		want        []string
	}{
		"other letters":         {"Plain.txt", "", []string{"Plain.txt", "plain (2).txt"}},
		"the second step fails": {"Plain.txt", "Plain.txt", []string{"plain.txt", "plain (2).txt"}},
		"a taken name":          {"plain (2).txt", "", []string{"plain.txt", "plain (2).txt"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := &sameInAnyCase{names: []string{"plain.txt", "plain (2).txt"}, refuses: test.refuses}
			err := remote{Session: server, ctx: t.Context()}.renameIn("/far", "plain.txt", test.to)
			if isDone := test.want[0] == test.to; isDone != (err == nil) || !slices.Equal(server.names, test.want) {
				t.Errorf("the names are %q, %v", server.names, err)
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
