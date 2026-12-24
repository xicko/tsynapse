//go:build darwin || linux

package agent

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/filelist"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) filesIn(provider, folder, query string) (nodelink.AgentFiles, error) {
	var answer nodelink.AgentFiles
	err := b.call(nodelink.MethodAgentFiles, nodelink.AgentFilesWanted{Provider: provider, Directory: folder, Query: query, Limit: 5}, &answer)
	return answer, err
}

func place(t *testing.T, folder string, names ...string) {
	t.Helper()
	for _, name := range names {
		file := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func pathsOf(files nodelink.AgentFiles) []string {
	var paths []string
	for _, file := range files.Files {
		paths = append(paths, file.Path)
	}
	return paths
}

func TestFilesOfTheFolderAreFound(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	app := b.computer.Folder("app")
	place(t, app, "main.go", "docs/Main Page.md", "src/domain/list.ts", "src/other.ts", "hid\u202eden-main.go", "line\nmain.go")
	for name, target := range map[string]string{"main-out": b.computer.Home, "main-in": filepath.Join(app, "main.go"), "main-gone": filepath.Join(app, "gone")} {
		if err := os.Symlink(target, filepath.Join(app, name)); err != nil {
			t.Fatal(err)
		}
	}
	place(t, b.computer.Home, "main-secret.txt")
	if err := os.Symlink(filepath.Join(b.computer.Home, "main-secret.txt"), filepath.Join(app, "main-secret")); err != nil {
		t.Fatal(err)
	}
	found, err := b.filesIn(claudeName, app, "MAIN")
	if want := []string{"docs/Main Page.md", "main.go", "src/domain/list.ts"}; err != nil || !found.Complete || !slices.Equal(slices.Sorted(slices.Values(pathsOf(found))), want) {
		t.Fatalf("found %+v, %v", found, err)
	}
	if found.Files[0].Path != "main.go" || found.Files[0].Insert != "@main.go" || found.Files[1].Insert != `@"docs/Main Page.md"` {
		t.Fatalf("found %+v", found.Files)
	}
	forCodex, err := b.filesIn(codexName, app, "page")
	if err != nil || len(forCodex.Files) != 1 || forCodex.Files[0].Insert != "`docs/Main Page.md`" {
		t.Fatalf("found %+v, %v", forCodex, err)
	}
	if _, err := b.filesIn(claudeName, b.computer.Home, "main"); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("another folder was searched: %v", err)
	}
	b.computer.Link("escape", b.computer.Home)
	if _, err := b.filesIn(claudeName, filepath.Join(b.computer.Root, "escape"), "main"); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("a link led to another folder: %v", err)
	}
	if _, err := b.filesIn(claudeName, app, strings.Repeat("a", queryLimit+1)); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a long query was taken: %v", err)
	}
	if log := b.log.String(); strings.Contains(log, "main") || strings.Contains(log, "Page") {
		t.Fatal("the log names a file")
	}
}

func TestTheClosestNamesComeFirst(t *testing.T) {
	t.Parallel()
	files := indexed(filelist.Found{Paths: []string{
		"src/user-list/readme.md", "src/ultimate.ts", "src/new-list.ts", "list", "src/list.ts", "src/checklist.ts", "a/very/long/way/to/list.ts", "other.go",
	}})
	want := []string{"list", "src/list.ts", "a/very/long/way/to/list.ts", "src/new-list.ts", "src/checklist.ts", "src/user-list/readme.md"}
	if got := files.match("List"); !slices.Equal(got, want) {
		t.Fatalf("order = %q", got)
	}
	if got := files.match("scnl"); !slices.Equal(got, []string{"src/new-list.ts"}) {
		t.Fatalf("letters in order = %q", got)
	}
	if got := files.match("./src/li"); !slices.Equal(got[:1], []string{"src/list.ts"}) {
		t.Fatalf("a path = %q", got)
	}
	if got := files.match(""); got[0] != "list" || len(got) != 8 {
		t.Fatalf("without a query = %q", got)
	}
}

func TestAnOldListAnswersWhileANewOneIsMade(t *testing.T) {
	t.Parallel()
	next := make(chan string, 1)
	lists := newFileLists(func(context.Context, string) folderFiles {
		return indexed(filelist.Found{Paths: []string{<-next}, Complete: true})
	})
	ask := func(directory string) []string {
		found, err := lists.of(t.Context(), directory)
		if err != nil {
			t.Fatal(err)
		}
		return found.match("")
	}
	next <- "first"
	if got := ask("app"); !slices.Equal(got, []string{"first"}) || !slices.Equal(ask("app"), got) {
		t.Fatalf("found %q", got)
	}
	lists.mutex.Lock()
	lists.kept[0].listedAt = lists.kept[0].listedAt.Add(-listFreshFor)
	lists.mutex.Unlock()
	if got := ask("app"); !slices.Equal(got, []string{"first"}) {
		t.Fatalf("while a new list is made: %q", got)
	}
	next <- "second"
	agenttest.Eventually(t, "the new list is there", func() bool { return slices.Equal(ask("app"), []string{"second"}) })
	for _, other := range []string{"b", "c", "d"} {
		next <- other
		ask(other)
	}
	if len(lists.kept) != listsKept || lists.kept[0].directory != "b" {
		t.Fatalf("%d lists are kept", len(lists.kept))
	}
	ended, cancel := contextThatEnded(t)
	defer cancel()
	if _, err := lists.of(ended, "slow"); err == nil {
		t.Fatal("a request that ended got an answer")
	}
	next <- "slow"
}
