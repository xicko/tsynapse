//go:build unix

package folders

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOurLinesComeFirstAndLeaveTheOthersAlone(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct{ before, first, after string }{
		"no file":                 {"", ourLines(), ""},
		"the text from before":    {oursBefore, ourLines(), ""},
		"it was longer":           {oursBefore + "*.tmp\n", ourLines(), "*.tmp\n"},
		"one of the owner":        {"!.config\n*.tmp", ourLines(), "!.config\n*.tmp"},
		"lines of another time":   {"*.a\n" + oursBegin + "\r\nold\r\n" + oursEnd + "\r\n*.b\r\n", ourLines(), "*.a\n*.b\r\n"},
		"with a sign for escapes": {"// mine\n#include more\n#escape = |\n*.tmp\n", "#escape = |\n" + ourLines(), "// mine\n#include more\n*.tmp\n"},
	} {
		written := withOurLines(one.before)
		if written != one.first+one.after {
			t.Errorf("%s: the file is\n%s", name, written)
		}
		if withOurLines(written) != written {
			t.Errorf("%s: a second time changes it", name)
		}
		if rest := withoutOurLines(written); rest != strings.TrimSuffix(one.first, ourLines())+one.after {
			t.Errorf("%s: %q is left", name, rest)
		}
	}
}

func TestAFolderFromBeforeGetsTheLinesAndGivesThemBack(t *testing.T) {
	b := newBench(t)
	personal, letters := b.folder("Personal"), b.folder("Letters")
	b.want(personal, letters)
	b.engineHolds("Personal", "Letters")
	b.end()
	b.write("Synced/Personal/.stignore", oursBefore)
	b.write("Synced/Letters/.stignore", "*.tmp\n")
	if err := os.Chmod(filepath.Join(b.home, "Synced/Letters/.stignore"), 0o640); err != nil {
		t.Fatal(err)
	}
	b.start()
	content := func(folder string) string {
		read, _ := os.ReadFile(filepath.Join(b.home, "Synced", folder, ".stignore"))
		return string(read)
	}
	b.until("both have the lines", func() bool {
		return content("Personal") == ourLines() && content("Letters") == ourLines()+"*.tmp\n"
	})
	if now := b.engineHolds("Personal", "Letters"); now.Folders[0].Paused || now.Folders[1].Paused {
		t.Fatalf("the folders rest: %+v", now.Folders)
	}
	b.want()
	b.engineHolds()
	b.until("the lines are gone", func() bool { return !b.has("Synced/Personal/.stignore") && content("Letters") == "*.tmp\n" })
	if details, err := os.Stat(filepath.Join(b.home, "Synced/Letters/.stignore")); err != nil || details.Mode().Perm() != 0o640 {
		t.Fatalf("the file of the owner is %v, %v", details, err)
	}
}

func TestAFolderWithoutTheLinesRestsAndSaysWhy(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	b.engineHolds("Personal")
	b.end()
	if err := os.Remove(filepath.Join(b.home, "Synced/Personal/.stignore")); err != nil {
		t.Fatal(err)
	}
	b.write("elsewhere.txt", "*.tmp\n")
	if err := os.Symlink(filepath.Join(b.home, "elsewhere.txt"), filepath.Join(b.home, "Synced/Personal/.stignore")); err != nil {
		t.Fatal(err)
	}
	b.start()
	b.until("the reason is told", func() bool { return b.problemOf(personal) == errNoLines.Error() })
	if now := b.engineHolds("Personal"); !now.Folders[0].Paused {
		t.Fatalf("the folder is synced without the lines: %+v", now.Folders[0])
	}
}
