//go:build unix

package explorer

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) carry(kind, to, whenThere string, paths ...string) nodelink.ExplorerJob {
	b.Helper()
	target := home(to)
	asked := nodelink.ExplorerNewJob{Key: fmt.Sprint(kind, to, whenThere, paths), Kind: kind, To: &target, WhenThere: whenThere}
	for _, path := range paths {
		asked.Items = append(asked.Items, home(path))
	}
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked)
	if err != nil {
		b.Fatal(err)
	}
	return told
}

func (b *bench) asks(id string) nodelink.ExplorerQuestion {
	b.Helper()
	var question *nodelink.ExplorerQuestion
	until.True(b.T, "the job to ask", func() bool {
		for _, one := range b.executor.jobs.list().Items {
			if one.ID == id && one.State == jobAsks {
				question = one.Question
			}
		}
		return question != nil
	})
	return *question
}

func (b *bench) reply(id, whenThere string, forAll bool) {
	b.Helper()
	if _, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerAnswer, nodelink.ExplorerAnswer{ID: id, WhenThere: whenThere, ForAll: forAll}); err != nil {
		b.Fatal(err)
	}
}

func (b *bench) tree() string {
	b.Helper()
	var all []string
	if err := fs.WalkDir(os.DirFS(b.home), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && path != "." {
			if entry.IsDir() {
				path += "/"
			}
			all = append(all, path)
		}
		return err
	}); err != nil {
		b.Fatal(err)
	}
	return strings.Join(all, " ")
}

func TestACopyIsWholeAndCanBeUndone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "one/deep/b.txt", "one/empty/", "to/there.txt")
	b.link("../to", "one/outside")
	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(b.home, "one", "a.txt"), old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(b.home, "one", "a.txt"), 0o640); err != nil {
		t.Fatal(err)
	}
	before := b.tree()
	told := b.ended(b.carry(jobCopy, "to", "", "one").ID)
	if told.State != jobDone || told.DoneFiles != 3 || *told.Files != 3 || told.DoneBytes != *told.Bytes || told.ProblemCount != 0 || !told.CanUndo {
		t.Errorf("the job is %+v", told)
	}
	if want := "one/ one/a.txt one/deep/ one/deep/b.txt one/empty/ one/outside to/ to/one/ to/one/a.txt to/one/deep/ to/one/deep/b.txt to/one/empty/ to/one/outside to/there.txt"; b.tree() != want {
		t.Errorf("there is %s", b.tree())
	}
	made, err := os.Lstat(filepath.Join(b.home, "to", "one", "a.txt"))
	if err != nil || !made.ModTime().Equal(old) || made.Mode().Perm() != 0o640 || b.content("to/one/deep/b.txt") != "one/deep/b.txt" {
		t.Errorf("the copy is %+v, %v", made, err)
	}
	back, err := b.undo(told.ID)
	if err != nil {
		t.Fatal(err)
	}
	if back = b.ended(back.ID); back.State != jobDone || back.ProblemCount != 0 || b.tree() != before {
		t.Errorf("the undo is %+v, and there is %s", back, b.tree())
	}
}

func TestAnUndoLeavesWhatChangedSince(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "one/b.txt", "to/")
	told := b.ended(b.carry(jobCopy, "to", "", "one").ID)
	if err := os.WriteFile(filepath.Join(b.home, "to", "one", "a.txt"), []byte("new work"), 0o600); err != nil {
		t.Fatal(err)
	}
	back, err := b.undo(told.ID)
	if err != nil {
		t.Fatal(err)
	}
	if back = b.ended(back.ID); back.ProblemCount != 2 || b.content("to/one/a.txt") != "new work" || len(b.left("to/one")) != 1 {
		t.Errorf("the undo is %+v, and there is %s", back, b.tree())
	}
}

func TestATakenNameIsAsked(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "one/b.txt", "one/c.txt", "one/d.txt", "to/a.txt", "to/b.txt", "to/c.txt", "to/d.txt")
	told := b.carry(jobCopy, "to", thereAsk, "one/a.txt", "one/b.txt", "one/c.txt", "one/d.txt")
	if question := b.asks(told.ID); question.Name != "a.txt" || *question.Here.SizeBytes != 9 || *question.There.SizeBytes != 8 {
		t.Errorf("the question is %+v", question)
	}
	if b.executor.Busy() != "" {
		t.Error("the computer stays awake for a question that nobody answers")
	}
	b.write("other.txt")
	b.ended(b.start(jobDelete, "other.txt").ID)
	b.reply(told.ID, thereSkip, false)
	until.True(t, "the next question", func() bool { return b.asks(told.ID).Name == "b.txt" })
	b.reply(told.ID, thereBoth, false)
	until.True(t, "the last question", func() bool { return b.asks(told.ID).Name == "c.txt" })
	b.reply(told.ID, thereReplace, true)
	told = b.ended(told.ID)
	if told.State != jobDone || told.DoneFiles != 3 || *told.Files != 3 || told.CanUndo {
		t.Errorf("the job is %+v", told)
	}
	for path, want := range map[string]string{"a.txt": "to/a.txt", "b.txt": "to/b.txt", "b (2).txt": "one/b.txt", "c.txt": "one/c.txt", "d.txt": "one/d.txt"} {
		if got := b.content("to/" + path); got != want {
			t.Errorf("%s has %q, want %q", path, got, want)
		}
	}
	_, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerAnswer, nodelink.ExplorerAnswer{ID: told.ID, WhenThere: thereSkip})
	b.wantRefused("an answer without a question", err, nodelink.CodeExplorerStale)
}

func TestAQuestionIsAskedAgainAfterARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("one/a.txt", "to/")
	content, err := os.Stat(filepath.Join(b.home, "one", "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(b.home, "to", "a.txt"), []byte("one/b.txt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(b.home, "to", "a.txt"), content.ModTime(), content.ModTime()); err != nil {
		t.Fatal(err)
	}
	stop := b.works()
	told := b.carry(jobCopy, "to", thereAsk, "one/a.txt")
	b.asks(told.ID)
	stop()
	b.works()
	b.asks(told.ID)
	b.reply(told.ID, thereBoth, false)
	if told = b.ended(told.ID); told.DoneFiles != 1 || b.content("to/a (2).txt") != "one/a.txt" {
		t.Errorf("the job is %+v, and there is %s", told, b.tree())
	}
}

func TestFoldersOfTheSameNameAreJoined(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{jobCopy, jobMove} {
		b := newBench(t)
		b.works()
		b.write("one/same/a.txt", "one/same/new.txt", "one/kind/x", "to/same/a.txt", "to/same/old.txt", "to/kind")
		told := b.ended(b.carry(kind, "to", thereReplace, "one/same", "one/kind").ID)
		if told.ProblemCount != 1 || told.Problems[0].Path != "one/kind" || told.Problems[0].Code != nodelink.CodeExplorerExists {
			t.Errorf("%s: the job is %+v", kind, told)
		}
		if b.content("to/same/a.txt") != "one/same/a.txt" || b.content("to/same/old.txt") != "to/same/old.txt" || b.content("to/same/new.txt") != "one/same/new.txt" || b.content("to/kind") != "to/kind" {
			t.Errorf("%s: there is %s", kind, b.tree())
		}
		if left := b.left("one"); (len(left) == 1) != (kind == jobMove) {
			t.Errorf("%s leaves %q", kind, left)
		}
	}
}

func TestACopyBesideItselfGetsANumber(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "b.txt")
	b.ended(b.carry(jobCopy, "", thereReplace, "one", "b.txt").ID)
	if want := "b (2).txt b.txt one/ one/a.txt one (2)/ one (2)/a.txt"; b.tree() != want {
		t.Errorf("there is %s", b.tree())
	}
	b.write("one/deep/")
	told := b.ended(b.carry(jobCopy, "one/deep", "", "one").ID)
	if told.State != jobFailed || told.Problems[0].Code != nodelink.CodeExplorerUnsupported {
		t.Errorf("a folder into itself is %+v", told)
	}
	if told = b.ended(b.carry(jobMove, "", "", "b.txt").ID); told.State != jobDone || b.content("b.txt") != "b.txt" {
		t.Errorf("a move to the same place is %+v", told)
	}
}

func TestAMoveTakesEverythingButWhatIsClosed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("plain/a.txt", "plain/deep/b.txt", ".config/tsynapse/node.env", ".config/other/c.txt", "to/tsynapse/hub.env")
	b.link("plain", "short")
	before := b.tree()
	told := b.ended(b.carry(jobMove, "to", "", "plain", "short").ID)
	if told.State != jobDone || told.DoneFiles != 3 || !told.CanUndo || b.content("to/plain/deep/b.txt") != "plain/deep/b.txt" {
		t.Errorf("the job is %+v", told)
	}
	back, err := b.undo(told.ID)
	if err != nil {
		t.Fatal(err)
	}
	if back = b.ended(back.ID); back.ProblemCount != 0 || b.tree() != before {
		t.Errorf("the undo is %+v, and there is %s", back, b.tree())
	}
	told = b.ended(b.carry(jobMove, "to", "", ".config").ID)
	if told.ProblemCount != 1 || told.Problems[0].Path != ".config/tsynapse" || b.content("to/.config/other/c.txt") != ".config/other/c.txt" || len(b.left(".config")) != 1 {
		t.Errorf("the job is %+v, and there is %s", told, b.tree())
	}
	b.write("evil/tsynapse/hub.env.txt", "evil/tsynapse/key")
	told = b.ended(b.carry(jobCopy, "to", thereReplace, "evil/tsynapse").ID)
	if told.State != jobFailed || told.Problems[0].Code != nodelink.CodeExplorerDenied || len(b.left("to/tsynapse")) != 1 {
		t.Errorf("a copy into a closed folder is %+v", told)
	}
}

func TestACopyGoesOnAfterARestartAndLeavesNoHalfFile(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("one/a.txt", "one/b.txt", "one/deep/c.txt", "to/")
	b.works()()
	told := b.carry(jobCopy, "to", thereAsk, "one")
	first := b.executor.jobs.next(t.Context())
	first.begin(b.executor.computer, nil, newShownArchives())
	into, err := first.openDiskTarget()
	if err != nil {
		t.Fatal(err)
	}
	if err := into.Root.Mkdir("one", 0o700); err != nil {
		t.Fatal(err)
	}
	first.remember(step{Kind: stepMade, Key: stop{place: "home", path: "one"}.key(), Path: "one", To: filepath.Join(into.Path, "one"), IsFolder: true})
	inside, err := into.Root.OpenRoot("one")
	if err != nil {
		t.Fatal(err)
	}
	source, err := first.openDisk(filepath.Join(b.home, "one"))
	if err != nil {
		t.Fatal(err)
	}
	details, err := source.Lstat("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	one := load{details: details, stop: stop{folder: source, name: "a.txt", path: "one/a.txt", real: filepath.Join(b.home, "one", "a.txt"), place: "home"}}
	one.into = onDisk{Folder: freename.Folder{Root: inside, Path: filepath.Join(into.Path, "one")}}
	if err := first.bringFile(one, "a.txt", false); err != nil {
		t.Fatal(err)
	}
	half := ".tsynapse-" + told.ID + ".part"
	b.write("to/one/" + half)
	first.leave()
	b.works()
	told = b.ended(told.ID)
	if told.State != jobDone || told.DoneFiles != 3 || *told.Files != 3 || told.ProblemCount != 0 || !told.CanUndo {
		t.Errorf("the job is %+v", told)
	}
	if left := b.left("to/one"); !slices.Equal(left, []string{"a.txt", "b.txt", "deep"}) {
		t.Errorf("there is %q", left)
	}
}

func TestAMoveToAnotherDiskTakesTheFilesAlong(t *testing.T) {
	t.Parallel()
	elsewhere := filepath.Join("/dev/shm", "explorer-"+rand.Text())
	if err := os.Mkdir(elsewhere, 0o700); err != nil {
		t.Skipf("there is no second disk here: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(elsewhere) })
	b := newBench(t)
	b.disks = []string{elsewhere}
	b.works()
	b.write("one/a.txt", "one/deep/b.txt", "one/.tsynapse-release/key", "two/c.txt")
	b.link("a.txt", "one/short")
	target := nodelink.ExplorerSpot{PlaceID: diskPrefix + elsewhere}
	told, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{Key: "far", Kind: jobMove, To: &target, Items: []nodelink.ExplorerSpot{home("one"), home("two")}})
	if err != nil {
		t.Fatal(err)
	}
	if told = b.ended(told.ID); told.State != jobDone || told.DoneFiles != 4 || told.ProblemCount != 1 || told.Problems[0].Path != "one/.tsynapse-release" || told.CanUndo {
		t.Errorf("the job is %+v", told)
	}
	if b.tree() != "one/ one/.tsynapse-release/ one/.tsynapse-release/key" {
		t.Errorf("there is still %s", b.tree())
	}
	content, err := fs.ReadFile(os.DirFS(elsewhere), "one/deep/b.txt")
	link, second := os.Readlink(filepath.Join(elsewhere, "one", "short"))
	if string(content) != "one/deep/b.txt" || link != "a.txt" || err != nil || second != nil {
		t.Errorf("it arrived as %q and %q, %v, %v", content, link, err, second)
	}
}

func TestAMoveThatDiedBeforeItTookTheSourceTakesItLater(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("one/a.txt", "one/b.txt", "to/one/")
	b.works()()
	told := b.carry(jobMove, "to", thereAsk, "one")
	first := b.executor.jobs.next(t.Context())
	first.begin(b.executor.computer, nil, newShownArchives())
	first.remember(step{Kind: stepEntered, Key: stop{place: "home", path: "one"}.key(), Path: "one", To: filepath.Join(b.home, "to", "one"), IsFolder: true})
	for _, name := range []string{"a.txt", "b.txt"} {
		details, err := os.Lstat(filepath.Join(b.home, "one", name))
		if err != nil {
			t.Fatal(err)
		}
		copied := filepath.Join(b.home, "to", "one", name)
		if err := os.Link(filepath.Join(b.home, "one", name), copied); err != nil {
			t.Fatal(err)
		}
		first.remember(step{Kind: stepCopied, Key: stop{place: "home", path: "one/" + name}.key(), Path: "one/" + name, To: copied, Files: 1, Bytes: details.Size(), ChangedAt: details.ModTime(), SourceAt: details.ModTime(), IsFinal: true})
	}
	first.leave()
	if err := os.Remove(filepath.Join(b.home, "one", "b.txt")); err != nil {
		t.Fatal(err)
	}
	b.write("one/b.txt")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(b.home, "one", "b.txt"), later, later); err != nil {
		t.Fatal(err)
	}
	b.works()
	told = b.ended(told.ID)
	if told.State != jobDone || told.DoneFiles != 2 || told.ProblemCount != 1 || told.Problems[0].Path != "one/b.txt" {
		t.Errorf("the job is %+v", told)
	}
	if left := b.left("one"); !slices.Equal(left, []string{"b.txt"}) || b.content("to/one/a.txt") != "one/a.txt" {
		t.Errorf("%q is left", left)
	}
}

func TestTwoChosenFilesOfOneNameBothArrive(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "two/a.txt", "one/same/c.txt", "two/same/c.txt", "to/a.txt")
	told := b.ended(b.carry(jobMove, "to", thereReplace, "one/a.txt", "two/a.txt", "one/same", "two/same").ID)
	if told.State != jobDone || told.DoneFiles != 4 || told.ProblemCount != 0 {
		t.Errorf("the job is %+v", told)
	}
	for path, want := range map[string]string{"a.txt": "one/a.txt", "a (2).txt": "two/a.txt", "same/c.txt": "one/same/c.txt", "same (2)/c.txt": "two/same/c.txt"} {
		if got := b.content("to/" + path); got != want {
			t.Errorf("%s has %q, want %q", path, got, want)
		}
	}
}

func TestAnAnswerCountsOnlyForTheFileThatWasShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "to/a.txt")
	told := b.carry(jobCopy, "to", thereAsk, "one/a.txt")
	b.asks(told.ID)
	if err := os.WriteFile(filepath.Join(b.home, "to", "a.txt"), []byte("the work of today"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.reply(told.ID, thereReplace, false)
	if question := b.asks(told.ID); *question.There.SizeBytes != 17 || b.content("to/a.txt") != "the work of today" {
		t.Errorf("the second question is %+v", question)
	}
	if err := os.Remove(filepath.Join(b.home, "to", "a.txt")); err != nil {
		t.Fatal(err)
	}
	b.reply(told.ID, thereSkip, false)
	if told = b.ended(told.ID); told.State != jobDone || b.content("to/a.txt") != "one/a.txt" {
		t.Errorf("the job is %+v", told)
	}
}

func TestAMoveLeavesASourceThatWasSavedMeanwhile(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("one/a.txt", "to/")
	var nobody worker
	folder, err := nobody.openDisk(filepath.Join(b.home, "one"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = folder.Close() }()
	into, err := nobody.openDisk(filepath.Join(b.home, "to"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = into.Close() }()
	details, err := folder.Lstat("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	b.write("one/new.txt")
	b.rename("one/new.txt", "one/a.txt")
	copied := load{stop: stop{folder: folder, name: "a.txt"}, details: details, into: into}
	if err := leaveOnlyTheCopy(copied); !errors.Is(err, errChanged) || b.content("one/a.txt") != "one/new.txt" {
		t.Errorf("a source that was saved meanwhile gives %v", err)
	}
	if copied.details, err = folder.Lstat("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := leaveOnlyTheCopy(copied); err != nil || len(b.left("one")) != 0 {
		t.Errorf("a source that stayed as it was gives %v", err)
	}
}

func TestAStoppedCopyLeavesNoHalfFile(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "darwin" {
		t.Skip("a Mac copies a file on the same disk at once")
	}
	b := newBench(t)
	b.write("one/a.txt", "to/")
	large := filepath.Join(b.home, "one", "large")
	if err := os.WriteFile(large, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(large, 64<<30); err != nil {
		t.Skipf("this disk takes no large file: %v", err)
	}
	b.works()
	told := b.carry(jobCopy, "to", "", "one/a.txt", "one/large")
	until.True(t, "the large file to move", func() bool { return b.executor.jobs.list().Items[0].DoneBytes > 1<<20 })
	if _, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: told.ID}); err != nil {
		t.Fatal(err)
	}
	until.True(t, "only the whole file to be left", func() bool { return slices.Equal(b.left("to"), []string{"a.txt"}) })
	if told = b.ended(told.ID); told.State != jobStopped || told.DoneFiles != 1 {
		t.Errorf("the job is %+v", told)
	}
}
