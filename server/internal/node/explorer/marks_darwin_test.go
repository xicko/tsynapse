package explorer

import (
	"context"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	tagsName  = "com.apple.metadata:_kMDItemUserTags"
	largeFork = 300_000

	fromInternet = "com.apple.quarantine"
)

func (b *bench) run(program string, arguments ...string) string {
	b.Helper()
	told, err := exec.CommandContext(context.WithoutCancel(b.Context()), program, arguments...).CombinedOutput()
	if err != nil {
		b.Fatalf("%s %q: %v, %s", program, arguments, err, told)
	}
	return string(told)
}

func (b *bench) dress(path, rule string) {
	b.Helper()
	full := filepath.Join(b.home, path)
	b.mark(path, tagsName, "red")
	b.mark(path, forkName, strings.Repeat("fork", largeFork/4))
	b.run("/bin/chmod", "+a", rule, full)
	b.run("/usr/bin/chflags", "hidden", full)
}

func readFork(path string) string {
	fork, err := os.ReadFile(filepath.Join(path, "..namedfork", "rsrc"))
	if err != nil {
		return err.Error()
	}
	return string(fork)
}

func (b *bench) dressOf(path string) string {
	var kept []string
	if readMark(path, tagsName) == "red" {
		kept = append(kept, "tags")
	}
	if readFork(path) == strings.Repeat("fork", largeFork/4) {
		kept = append(kept, "fork")
	}
	if strings.Contains(b.run("/bin/ls", "-lde", path), "everyone deny") {
		kept = append(kept, "rules")
	}
	if details, err := os.Lstat(path); err == nil && isMarkedHidden(details) {
		kept = append(kept, "hidden")
	}
	return strings.Join(kept, " ")
}

func TestACopyOnAMacKeepsWhatTheFinderKeeps(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "one/locked.txt", "shared/b.txt", "to/")
	b.dress("one/a.txt", "everyone deny delete")
	b.run("/usr/bin/chflags", "uchg", filepath.Join(b.home, "one", "locked.txt"))
	t.Cleanup(func() { b.run("/usr/bin/chflags", "nouchg", filepath.Join(b.home, "one", "locked.txt")) })
	b.run("/bin/chmod", "+a", "everyone allow read,file_inherit", filepath.Join(b.home, "shared"))
	b.write("shared/c.txt")
	t.Cleanup(func() { b.run("/bin/chmod", "-R", "-N", b.home) })
	told := b.ended(b.carry(jobCopy, "to", "", "one", "shared").ID)
	if told.ProblemCount != 0 || told.DoneFiles != 4 {
		t.Errorf("the job is %+v", told)
	}
	if kept := b.dressOf(filepath.Join(b.home, "to", "one", "a.txt")); kept != "tags fork rules hidden" {
		t.Errorf("the copy keeps %q", kept)
	}
	if rules := b.run("/bin/ls", "-le", filepath.Join(b.home, "to", "shared")); strings.Count(rules, "everyone inherited allow read") != 2 {
		t.Errorf("the rules of the folder do not reach its files: %s", rules)
	}
	if left := b.left("to/one"); !slices.Equal(left, []string{"a.txt", "locked.txt"}) || b.content("to/one/locked.txt") != "one/locked.txt" {
		t.Errorf("there is %q", left)
	}
}

func onEachDisk(t *testing.T, try func(b *bench, disk string, target nodelink.ExplorerSpot, keepsRules bool)) {
	disks := filepath.SplitList(os.Getenv("TSYN_TRY_DISKS"))
	if len(disks) == 0 {
		t.Skip("set TSYN_TRY_DISKS to the folders of other disks, such as small images of hdiutil, to move files to them")
	}
	for _, disk := range disks {
		t.Run(filepath.Base(disk), func(t *testing.T) {
			b := newBench(t)
			folder := filepath.Join(disk, "try-"+rand.Text())
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.RemoveAll(folder); err != nil {
					t.Error(err)
				}
			})
			opened, err := os.Open(folder)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = opened.Close() }()
			b.disks = []string{disk}
			b.works()
			try(b, folder, nodelink.ExplorerSpot{PlaceID: diskPrefix + disk, Path: filepath.Base(folder)}, !keepsMarksApart(opened))
		})
	}
}

func (b *bench) send(kind string, target nodelink.ExplorerSpot, items ...nodelink.ExplorerSpot) nodelink.ExplorerJob {
	b.Helper()
	asked := nodelink.ExplorerNewJob{Key: kind + target.PlaceID + items[0].Path, Kind: kind, Items: items}
	if kind != jobDelete {
		asked.To = &target
	}
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
	if err != nil {
		b.Fatal(err)
	}
	return b.ended(told.ID)
}

func namesOn(b *bench, disk string) []string {
	b.Helper()
	var nobody worker
	folder, err := nobody.openDisk(disk)
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = folder.Close() }()
	names, err := folder.Names()
	if err != nil {
		b.Fatal(err)
	}
	return slices.DeleteFunc(names, func(name string) bool { return name == ".fseventsd" })
}

func reasonsOf(told nodelink.ExplorerJob) []string {
	var reasons []string
	for _, problem := range told.Problems {
		reasons = append(reasons, problem.Path+": "+problem.Reason)
	}
	return reasons
}

func TestAMoveToAnotherDiskOfAMacKeepsWhatTheFinderKeeps(t *testing.T) {
	onEachDisk(t, func(b *bench, disk string, target nodelink.ExplorerSpot, keepsRules bool) {
		b.write("one/a.txt", "one/b.txt", "back/")
		b.mark("one", tagsName, "red")
		b.mark("one/b.txt", fromInternet, "0081;00000000;Try;")
		b.dress("one/a.txt", "everyone deny execute")
		want, reasons := "tags fork rules hidden", []string(nil)
		if !keepsRules {
			want, reasons = "tags fork hidden", []string{"one/a.txt: " + errNoRules.Message}
		}
		told := b.send(jobMove, target, home("one"))
		if told.State != jobDone || told.DoneFiles != 2 || !slices.Equal(reasonsOf(told), reasons) || b.tree() != "back/" {
			b.Errorf("the move there is %+v, and %s is left", told, b.tree())
		}
		if kept := b.dressOf(filepath.Join(disk, "one", "a.txt")); kept != want || readMark(filepath.Join(disk, "one"), tagsName) != "red" {
			b.Errorf("%q arrived", kept)
		}
		if note := readMark(filepath.Join(disk, "one", "b.txt"), fromInternet); !strings.HasSuffix(note, ";00000000;Try;") {
			b.Errorf("macOS does not know any more that a file is from the internet: %q", note)
		}
		target.Path += "/one"
		told = b.send(jobMove, home("back"), target)
		if told.State != jobDone || told.DoneFiles != 2 || *told.Files != 2 || told.ProblemCount != 0 || b.tree() != "back/ back/one/ back/one/a.txt back/one/b.txt" {
			b.Errorf("the move back is %+v, and there is %s", told, b.tree())
		}
		if kept := b.dressOf(filepath.Join(b.home, "back", "one", "a.txt")); kept != want || readMark(filepath.Join(b.home, "back", "one"), tagsName) != "red" {
			b.Errorf("%q came back", kept)
		}
		if left := namesOn(b, disk); len(left) != 0 {
			b.Errorf("%q is left on the other disk", left)
		}
	})
}

func TestADiskThatKeepsMarksBesideAFileCountsThemWithTheFile(t *testing.T) {
	onEachDisk(t, func(b *bench, disk string, target nodelink.ExplorerSpot, keepsRules bool) {
		if keepsRules {
			b.Skip("this disk keeps the marks in the file")
		}
		b.write("one/b.txt", "a.txt")
		b.mark("one", tagsName, "red")
		b.mark("one/b.txt", tagsName, "red")
		b.mark("a.txt", tagsName, "red")
		b.send(jobCopy, target, home("one"), home("a.txt"))
		if err := os.WriteFile(filepath.Join(disk, "._alone"), []byte("a file of its own"), 0o600); err != nil {
			b.Fatal(err)
		}
		at := func(name string) nodelink.ExplorerSpot {
			return nodelink.ExplorerSpot{PlaceID: target.PlaceID, Path: target.Path + "/" + name}
		}
		if told := b.send(jobDelete, target, at("._a.txt"), at("a.txt"), at("one"), at("._one")); told.State != jobDone || told.DoneFiles != 2 || *told.Files != 2 || told.ProblemCount != 0 {
			b.Errorf("the job is %+v", told)
		}
		if left := namesOn(b, disk); !slices.Equal(left, []string{"._alone"}) {
			b.Errorf("there is %q", left)
		}
	})
}

func TestAMoveLeavesAFileWhoseForkCannotArrive(t *testing.T) {
	onEachDisk(t, func(b *bench, disk string, target nodelink.ExplorerSpot, keepsRules bool) {
		if keepsRules {
			b.Skip("this disk keeps the fork in the file")
		}
		path := "one/" + strings.Repeat("n", 254)
		b.write(path)
		fork := strings.Repeat("fork", largeFork/4)
		b.mark(path, forkName, fork)
		told := b.send(jobMove, target, home(path))
		if told.State != jobFailed || !slices.Equal(reasonsOf(told), []string{path + ": " + errNoFork.Message}) || readFork(filepath.Join(b.home, path)) != fork {
			b.Errorf("the move is %+v", told)
		}
		if left := namesOn(b, disk); len(left) != 0 {
			b.Errorf("%q is left on the other disk", left)
		}
		told = b.send(jobCopy, target, home(path))
		if told.DoneFiles != 1 || !slices.Equal(reasonsOf(told), []string{path + ": " + errCutFork.Message}) || len(namesOn(b, disk)) != 1 {
			b.Errorf("the copy is %+v, and there is %q", told, namesOn(b, disk))
		}
	})
}

func TestAForkThatFillsTheDiskEndsTheJob(t *testing.T) {
	const mostRoom = 64 << 20
	onEachDisk(t, func(b *bench, disk string, target nodelink.ExplorerSpot, _ bool) {
		opened, err := os.Open(disk)
		if err != nil {
			b.Fatal(err)
		}
		defer func() { _ = opened.Close() }()
		if hasRoomFor(opened, map[string]int{forkName: mostRoom}) {
			b.Skip("this disk is too large to fill")
		}
		b.write("one/a.txt")
		fork := strings.Repeat("fork", mostRoom/4)
		b.mark("one/a.txt", forkName, fork)
		told := b.send(jobMove, target, home("one/a.txt"))
		if told.State != jobFailed || !slices.Equal(reasonsOf(told), []string{"one/a.txt: " + errFull.Message}) || readFork(filepath.Join(b.home, "one", "a.txt")) != fork {
			b.Errorf("the move is %+v", told)
		}
		if left := namesOn(b, disk); len(left) != 0 {
			b.Errorf("%q is left on the other disk", left)
		}
	})
}
