//go:build unix

package explorer

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/node/trash"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) throwsInto() (can string) {
	b.Helper()
	can = b.TempDir()
	number := 0
	b.executor.computer.throw = func(_ context.Context, paths []string, check func(path string) error, tell func(path string, thrown trash.Thrown, err error)) {
		for _, path := range paths {
			if strings.HasSuffix(path, "no trash") {
				tell(path, trash.Thrown{}, trash.ErrNone)
				continue
			}
			if err := check(path); err != nil {
				tell(path, trash.Thrown{}, err)
				continue
			}
			number++
			thrown := trash.Thrown{From: path, Kept: filepath.Join(can, strconv.Itoa(number))}
			from, err := freename.Open(filepath.Dir(path))
			if err != nil {
				b.Error(err)
				return
			}
			to, err := freename.Open(can)
			if err != nil {
				b.Error(err)
				return
			}
			tell(path, thrown, freename.Move(from, filepath.Base(path), to, filepath.Base(thrown.Kept)))
		}
	}
	return can
}

func (b *bench) undo(id string) (nodelink.ExplorerJob, error) {
	b.Helper()
	return ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerUndo, nodelink.ExplorerJobID{ID: id})
}

func TestWhatWentToTheTrashComesBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.throwsInto()
	b.write("one/a.txt", "one/deep/b.txt", "two.txt", "stays/no trash", ".config/tsynapse/node.env")
	b.link("one", "short")
	b.works()
	told := b.ended(b.start(jobTrash, "one", "two.txt", "short", "stays/no trash", ".config").ID)
	if told.State != jobDone || told.DoneFiles != 4 || *told.Files != 5 || told.ProblemCount != 2 || !told.CanUndo {
		t.Errorf("the job is %+v", told)
	}
	codes := map[string]nodelink.Code{"stays/no trash": nodelink.CodeExplorerUnsupported, ".config": nodelink.CodeExplorerDenied}
	for _, problem := range told.Problems {
		if codes[problem.Path] != problem.Code {
			t.Errorf("a problem is %+v", problem)
		}
	}
	if left := b.left(""); !slices.Equal(left, []string{".config", "stays"}) {
		t.Fatalf("%q is left", left)
	}
	b.write("two.txt/new")
	back, err := b.undo(told.ID)
	if err != nil || back.ID == told.ID {
		t.Fatalf("the undo is %+v, %v", back, err)
	}
	if again, err := b.undo(told.ID); err != nil || again.ID != back.ID {
		t.Errorf("a second press gives %+v, %v", again, err)
	}
	back = b.ended(back.ID)
	if back.State != jobDone || back.DoneFiles != 3 || back.ProblemCount != 1 || back.Problems[0].Path != "two.txt" || back.Problems[0].Code != nodelink.CodeExplorerExists || back.CanUndo {
		t.Errorf("the undo ended as %+v", back)
	}
	if b.content("one/deep/b.txt") != "one/deep/b.txt" || b.content("two.txt/new") != "two.txt/new" || b.content("short/a.txt") != "one/a.txt" {
		t.Error("not everything is back, or something was replaced")
	}
	if b.ended(told.ID).CanUndo {
		t.Error("the first job can be undone twice")
	}
	_, err = b.undo(back.ID)
	b.wantRefused("the undo of an undo", err, nodelink.CodeExplorerStale)
	_, err = b.undo("unknown")
	b.wantRefused("an unknown job", err, nodelink.CodeExplorerMissing)
}

func TestAnUndoGoesOnAfterARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	can := b.throwsInto()
	b.write("a.txt", "b.txt")
	end := b.works()
	told := b.ended(b.start(jobTrash, "a.txt", "b.txt").ID)
	end()
	back, err := b.undo(told.ID)
	if err != nil {
		t.Fatal(err)
	}
	b.executor.jobs.next(t.Context()).leave()
	if err := os.Rename(filepath.Join(can, "2"), filepath.Join(b.home, "b.txt")); err != nil {
		t.Fatal(err)
	}
	b.works()
	if back = b.ended(back.ID); back.State != jobDone || back.DoneFiles != 2 || back.ProblemCount != 0 || b.content("a.txt") != "a.txt" {
		t.Errorf("the undo ended as %+v", back)
	}
}

func TestAnUndoWaitsUntilTheJobItselfIsOver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.throwsInto()
	throw := b.executor.computer.throw
	halfway, goesOn := make(chan struct{}), make(chan struct{})
	b.executor.computer.throw = func(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown trash.Thrown, err error)) {
		throw(ctx, paths[:1], check, tell)
		close(halfway)
		<-goesOn
		throw(ctx, paths[1:], check, tell)
	}
	b.write("a.txt", "b.txt")
	b.works()
	id := b.start(jobTrash, "a.txt", "b.txt").ID
	<-halfway
	if told := b.jobNow(id); told.CanUndo {
		t.Errorf("a job that still runs is %+v", told)
	}
	_, err := b.undo(id)
	b.wantRefused("the undo of a job that still runs", err, nodelink.CodeExplorerBusy)
	if _, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: id}); err != nil {
		t.Fatal(err)
	}
	back, err := b.undo(id)
	if err != nil || b.jobNow(back.ID).State != jobWaiting {
		t.Fatalf("the undo is %+v, %v", back, err)
	}
	close(goesOn)
	if back = b.ended(back.ID); back.DoneFiles != 2 || b.content("a.txt") != "a.txt" || b.content("b.txt") != "b.txt" {
		t.Errorf("the undo ended as %+v", back)
	}
}

func TestAnUndoWithoutItsStepsSaysSo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.throwsInto()
	b.write("a.txt")
	b.works()
	id := b.ended(b.start(jobTrash, "a.txt").ID).ID
	if err := os.Truncate(filepath.Join(b.state, storeFolder, id+stepsEnd), 0); err != nil {
		t.Fatal(err)
	}
	back, err := b.undo(id)
	if err != nil {
		t.Fatal(err)
	}
	if back = b.ended(back.ID); back.State != jobFailed || back.Problems[0].Code != nodelink.CodeExplorerStale {
		t.Errorf("the undo ended as %+v", back)
	}
	_, err = ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, nodelink.ExplorerNewJob{Kind: jobDelete, Items: []nodelink.ExplorerSpot{home("b.txt")}})
	b.wantRefused("a job without a key", err, nodelink.CodeInvalid)
}

func TestAStepThatWasCutOffLosesOnlyItself(t *testing.T) {
	t.Parallel()
	kept, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer kept.close()
	file, err := kept.follow("j")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("\n{\"path\":\"a\"}\n\n{\"path\":\"b\n{\"path\":\"c\"}\n"); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if steps, err := kept.steps("j"); err != nil || len(steps) != 2 || steps[1].Path != "c" {
		t.Errorf("the steps are %+v, %v", steps, err)
	}
	if steps, err := kept.steps("nothing"); err != nil || steps != nil {
		t.Errorf("no steps are %+v, %v", steps, err)
	}
}
