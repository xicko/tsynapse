//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) notesFolder(project string) string {
	b.t.Helper()
	resolved, err := filepath.EvalSymlinks(project)
	if err != nil {
		b.t.Fatal(err)
	}
	return filepath.Join(b.computer.Home, claudeName, "projects", notInFolderName.ReplaceAllString(resolved, "-"), "memory")
}

func (b *bench) keepNote(folder, name, content string, age time.Duration) {
	b.t.Helper()
	path := filepath.Join(folder, name)
	agenttest.Write(b.t, path, content)
	at := time.Now().Add(-age)
	if err := os.Chtimes(path, at, at); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) notes(directory string) []nodelink.AgentNote {
	b.t.Helper()
	var answer nodelink.AgentNotes
	if err := b.call(nodelink.MethodAgentNotes, nodelink.AgentNotesWanted{Directory: directory}, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer.Notes
}

func (b *bench) readNote(directory, name string) nodelink.AgentNoteRead {
	b.t.Helper()
	var answer nodelink.AgentNoteRead
	if err := b.call(nodelink.MethodAgentNote, nodelink.AgentNoteWanted{Directory: directory, Name: name}, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func (b *bench) deleteNote(directory, name, version string) bool {
	b.t.Helper()
	var answer nodelink.AgentNoteDeleted
	if err := b.call(nodelink.MethodAgentDeleteNote, nodelink.AgentNoteDelete{Directory: directory, Name: name, Version: version}, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer.Deleted
}

const (
	indexOfNotes = "# Notes\n- [Use pnpm](use-pnpm.md) - never npm\n- [Old](old.md) - see use-pnpm.md\n"
	noteOnPnpm   = "---\nname: use-pnpm\ndescription: Use pnpm: never npm\nmetadata:\n  type: feedback\n---\n\nAlways pnpm.\n"
)

func TestTheNotesOfAProjectAreListedAndRead(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	project := b.computer.Folder("my.shop")
	if found := b.notes(project); len(found) != 0 {
		t.Fatalf("without notes the computer told %+v", found)
	}
	folder := b.notesFolder(project)
	b.keepNote(folder, notesIndex, indexOfNotes, 0)
	b.keepNote(folder, "use-pnpm.md", noteOnPnpm, time.Hour)
	b.keepNote(folder, "plain.md", "No head.", time.Minute)
	b.keepNote(folder, "key.txt", secret, 0)
	found := b.notes(project)
	if len(found) != 2 || found[0].Name != "plain.md" || found[0].Title != "plain" || found[0].About != "" {
		t.Fatalf("the computer told %+v", found)
	}
	if found[1].Title != "Use pnpm" || found[1].About != "Use pnpm: never npm" {
		t.Fatalf("the computer told %+v", found[1])
	}
	if read := b.readNote(project, "use-pnpm.md"); read.Text != "Always pnpm." {
		t.Fatalf("the note is %q", read.Text)
	}
}

func TestADeletedNoteLeavesTheIndexToo(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	project := b.computer.Folder("app")
	folder := b.notesFolder(project)
	b.keepNote(folder, notesIndex, indexOfNotes, 0)
	b.keepNote(folder, "use-pnpm.md", noteOnPnpm, 0)
	b.keepNote(folder, "old.md", "Old.", 0)
	version := b.readNote(project, "use-pnpm.md").Version
	b.keepNote(folder, "use-pnpm.md", noteOnPnpm+"More.\n", 0)
	if b.deleteNote(project, "use-pnpm.md", version) {
		t.Fatal("a note that changed meanwhile was deleted")
	}
	wantContent(t, filepath.Join(folder, notesIndex), indexOfNotes)
	if !b.deleteNote(project, "use-pnpm.md", b.readNote(project, "use-pnpm.md").Version) {
		t.Fatal("the note was not deleted")
	}
	wantContent(t, filepath.Join(folder, notesIndex), "# Notes\n- [Old](old.md) - see use-pnpm.md\n")
	wantFiles(t, folder, notesIndex, "old.md")
	if !b.deleteNote(project, "use-pnpm.md", version) {
		t.Fatal("a note that is gone already is no failure")
	}
}

func TestAWorktreeHasTheNotesOfItsProject(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	project := b.computer.Folder("app")
	b.computer.Git(project, "init", "--quiet")
	b.computer.Git(project, "commit", "--quiet", "--allow-empty", "-m", "first")
	worktree := filepath.Join(b.computer.Root, "beside")
	b.computer.Git(project, "worktree", "add", "--quiet", worktree)
	b.keepNote(b.notesFolder(project), "one.md", "One.", 0)
	below := filepath.Join(project, "below")
	if err := os.Mkdir(below, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{worktree, below} {
		if found := b.notes(folder); len(found) != 1 || found[0].Name != "one.md" {
			t.Fatalf("in %s the computer told %+v", filepath.Base(folder), found)
		}
	}
}

func TestOnlyNotesAreReadAndDeleted(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	project := b.computer.Folder("app")
	folder := b.notesFolder(project)
	b.keepNote(folder, notesIndex, indexOfNotes, 0)
	outside := filepath.Join(t.TempDir(), "private.md")
	agenttest.Write(t, outside, secret)
	if err := os.Symlink(outside, filepath.Join(folder, "linked.md")); err != nil {
		t.Fatal(err)
	}
	if found := b.notes(project); len(found) != 0 {
		t.Fatalf("the computer told %+v", found)
	}
	for _, name := range []string{notesIndex, "../one.md", "/etc/one.md", ".one.md", "one.txt", "", `a\b.md`, "linked.md"} {
		if err := b.call(nodelink.MethodAgentNote, nodelink.AgentNoteWanted{Directory: project, Name: name}, nil); err == nil {
			t.Errorf("%q was read", name)
		}
		if err := b.call(nodelink.MethodAgentDeleteNote, nodelink.AgentNoteDelete{Directory: project, Name: name}, nil); err == nil {
			t.Errorf("%q was deleted", name)
		}
	}
	err := b.call(nodelink.MethodAgentNotes, nodelink.AgentNotesWanted{Directory: filepath.Dir(outside)}, nil)
	if !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("a folder outside was answered with %v", err)
	}
	wantContent(t, outside, secret)
}

func TestTheOwnerCanKeepTheNotesElsewhere(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	project := b.computer.Folder("app")
	elsewhere := filepath.Join(b.computer.Home, claudeName, "own-notes")
	b.keepNote(elsewhere, "one.md", "One.", 0)
	agenttest.Write(t, filepath.Join(b.computer.Home, claudeName, "settings.json"), `{"autoMemoryDirectory":"`+elsewhere+`"}`)
	if found := b.notes(project); len(found) != 1 {
		t.Fatalf("the computer told %+v", found)
	}
}
