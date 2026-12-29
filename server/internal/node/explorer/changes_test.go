//go:build unix

package explorer

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) change(method, path, name string) (nodelink.ExplorerEntry, error) {
	b.Helper()
	return ask[nodelink.ExplorerEntry](b, method, nodelink.ExplorerNamed{ExplorerSpot: home(path), Name: name})
}

func (b *bench) content(path string) string {
	b.Helper()
	content, err := fs.ReadFile(os.DirFS(b.home), path)
	if err != nil {
		return err.Error()
	}
	return string(content)
}

func TestAFolderIsMadeAndNeverReplacesAnything(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("deep/", "taken.txt")
	b.link("deep", "short")
	made, err := b.change(nodelink.MethodExplorerMakeFolder, "short", "caf‛E9 new")
	if err != nil {
		t.Skipf("this disk takes only names in UTF-8: %v", err)
	}
	if made.Kind != kindFolder || made.Name != "caf‛E9 new" || made.ChangedAt == nil {
		t.Errorf("the folder is %+v", made)
	}
	if _, err := os.Stat(filepath.Join(b.home, "deep", "caf\xe9 new")); err != nil {
		t.Error(err)
	}
	for name, code := range map[string]nodelink.Code{
		"taken.txt": nodelink.CodeExplorerExists, "short": nodelink.CodeExplorerExists, "a/b": nodelink.CodeExplorerBadName, "..": nodelink.CodeExplorerBadName,
		"": nodelink.CodeExplorerBadName, "Node.env": nodelink.CodeExplorerBadName, ".tsynapse-release": nodelink.CodeExplorerBadName,
		strings.Repeat("a", 300): nodelink.CodeExplorerBadName,
	} {
		_, err := b.change(nodelink.MethodExplorerMakeFolder, "", name)
		b.wantRefused("make "+name, err, code)
	}
	_, err = b.change(nodelink.MethodExplorerMakeFolder, "taken.txt", "a")
	b.wantRefused("a folder in a file", err, nodelink.CodeExplorerUnsupported)
	_, err = b.change(nodelink.MethodExplorerMakeFolder, "nothing", "a")
	b.wantRefused("a folder in nothing", err, nodelink.CodeExplorerMissing)
}

func TestANewNameNeverReplacesAnything(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("a.txt", "b.txt", "deep/c.txt", "empty/")
	b.link("deep", "short")
	b.link("nowhere", "broken")
	for _, step := range []struct{ path, name string }{{"a.txt", "b.txt"}, {"deep", "empty"}, {"a.txt", "empty"}, {"a.txt", "broken"}, {"short", "deep"}} {
		_, err := b.change(nodelink.MethodExplorerRename, step.path, step.name)
		b.wantRefused(step.path+" to "+step.name, err, nodelink.CodeExplorerExists)
	}
	if a, second := b.content("a.txt"), b.content("b.txt"); a != "a.txt" || second != "b.txt" {
		t.Errorf("the files have %q and %q now", a, second)
	}
	told, err := b.change(nodelink.MethodExplorerRename, "short", "shorter")
	if err != nil || told.Kind != kindLink || told.LeadsTo != kindFolder || b.content("deep/c.txt") != "deep/c.txt" {
		t.Errorf("a link becomes %+v, %v", told, err)
	}
	if told, err := b.change(nodelink.MethodExplorerRename, "shorter/c.txt", "C.txt"); err != nil || told.Name != "C.txt" || b.content("deep/C.txt") != "deep/c.txt" {
		t.Errorf("a file becomes %+v, %v", told, err)
	}
	if _, err := b.change(nodelink.MethodExplorerRename, "a.txt", "a.txt"); err != nil {
		t.Errorf("the same name again: %v", err)
	}
	_, err = b.change(nodelink.MethodExplorerRename, "", "other")
	b.wantRefused("the place itself", err, nodelink.CodeExplorerBadName)
	_, err = b.change(nodelink.MethodExplorerRename, "nothing", "other")
	b.wantRefused("nothing", err, nodelink.CodeExplorerMissing)
}

func TestNothingMovesTheFolderOfTsynapse(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write(".config/tsynapse/node.env", ".config/other/", "release/.tsynapse-release/key", "hub/hub.env", "apart/")
	b.executor.computer.kept = []string{b.executor.computer.own, filepath.Join(b.home, "nowhere"), filepath.Join(b.home, "kept")}
	b.link("release/.tsynapse-release", "kept")
	for _, path := range []string{".config", ".config/tsynapse", "release", "hub", "hub/hub.env", "kept/key"} {
		_, err := b.change(nodelink.MethodExplorerRename, path, "elsewhere")
		b.wantRefused("rename "+path, err, nodelink.CodeExplorerDenied)
	}
	for _, name := range []string{"node.env", "HUB.ENV", "com.xicko.tsynapse.desktop"} {
		_, err := b.change(nodelink.MethodExplorerRename, "apart", name)
		b.wantRefused("rename to "+name, err, nodelink.CodeExplorerBadName)
	}
	_, err := b.change(nodelink.MethodExplorerMakeFolder, ".config/tsynapse", "a")
	b.wantRefused("a folder in it", err, nodelink.CodeExplorerDenied)
	if _, err := b.change(nodelink.MethodExplorerRename, ".config/other", "another"); err != nil {
		t.Errorf("the folder beside it: %v", err)
	}
}

func TestAFailureOfTheDiskSaysWhatItWas(t *testing.T) {
	t.Parallel()
	for failure, code := range map[error]nodelink.Code{
		unix.ENOSPC: nodelink.CodeExplorerFull, unix.EDQUOT: nodelink.CodeExplorerFull, unix.EBUSY: nodelink.CodeExplorerBusy, unix.EROFS: nodelink.CodeExplorerDenied,
		unix.EACCES: nodelink.CodeExplorerDenied, unix.EEXIST: nodelink.CodeExplorerExists, unix.EIO: nodelink.CodeExplorerFailed,
	} {
		if err := explained(&fs.PathError{Op: "mkdir", Path: "a", Err: failure}); !nodelink.HasCode(err, code) {
			t.Errorf("%v gives %v", failure, err)
		}
	}
}
