//go:build unix

package explorer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/trash"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) rename(from, to string) {
	b.Helper()
	if err := os.Rename(filepath.Join(b.home, from), filepath.Join(b.home, to)); err != nil {
		b.Fatal(err)
	}
}

func (b *bench) knowsTheBirthOfFiles() {
	b.Helper()
	b.write("born")
	if bornAt(filepath.Join(b.home, "born")).IsZero() {
		b.Skip("this disk does not tell when a file was made")
	}
}

func (b *bench) writeLater(path, first string) {
	b.Helper()
	full, before := filepath.Join(b.home, path), bornAt(first)
	until.True(b, "the clock goes on between two files", func() bool {
		if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
			b.Fatal(err)
		}
		b.write(path)
		return !bornAt(full).Equal(before)
	})
}

func (b *bench) wantUntouched(told nodelink.ExplorerJob, problems int, paths ...string) {
	b.Helper()
	if told.ProblemCount != problems || told.Problems[0].Code != nodelink.CodeExplorerStale {
		b.Errorf("the job ended as %+v", told)
	}
	for _, path := range paths {
		if _, err := os.Lstat(filepath.Join(b.home, path)); err != nil {
			b.Errorf("%s was touched: %v", path, err)
		}
	}
}

func TestOnlyTheChosenFileIsDeletedAndNotAnotherWithItsName(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{jobDelete, jobTrash} {
		b := newBench(t)
		b.knowsTheBirthOfFiles()
		b.throwsInto()
		b.write("project/old.txt", "report.txt")
		b.works()()
		id := b.start(kind, "project", "report.txt", "later.txt").ID
		b.executor.jobs.next(t.Context()).leave()
		b.rename("project", "project before")
		b.rename("report.txt", "report before.txt")
		b.write("project/new.txt", "later.txt")
		b.writeLater("report.txt", filepath.Join(b.home, "report before.txt"))
		b.works()
		b.wantUntouched(b.ended(id), 3, "project/new.txt", "project before/old.txt", "report.txt", "report before.txt", "later.txt")
	}
}

func TestAFolderThatBecomesALinkBeforeTheTrashTakesItsFileLosesNothing(t *testing.T) {
	t.Parallel()
	for _, isLate := range []bool{false, true} {
		b := newBench(t)
		b.knowsTheBirthOfFiles()
		b.throwsInto()
		b.write("work/a.txt")
		b.writeLater(".config/tsynapse/a.txt", filepath.Join(b.home, "work/a.txt"))
		throw := b.executor.computer.throw
		b.executor.computer.throw = func(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown trash.Thrown, err error)) {
			swap := func() {
				b.rename("work", "before")
				b.link(".config/tsynapse", "work")
			}
			if !isLate {
				swap()
			}
			throw(ctx, paths, func(path string) error {
				err := check(path)
				if isLate {
					swap()
				}
				return err
			}, tell)
		}
		b.works()
		told := b.ended(b.start(jobTrash, "work/a.txt").ID)
		if told.State != jobFailed || told.CanUndo || b.content("before/a.txt") != "work/a.txt" || b.content(".config/tsynapse/a.txt") != ".config/tsynapse/a.txt" {
			t.Errorf("late %v: the job ended as %+v", isLate, told)
		}
	}
}

func TestAnUndoBringsBackOnlyTheFileThatWasThrownAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.knowsTheBirthOfFiles()
	can := b.throwsInto()
	b.write("a.txt")
	b.works()
	told := b.ended(b.start(jobTrash, "a.txt").ID)
	kept, elsewhere := filepath.Join(can, "1"), filepath.Join(can, "elsewhere")
	b.writeLater("another", kept)
	if err := errors.Join(os.Rename(kept, elsewhere), os.Rename(filepath.Join(b.home, "another"), kept)); err != nil {
		t.Fatal(err)
	}
	back, err := b.undo(told.ID)
	if err != nil {
		t.Fatal(err)
	}
	if back = b.ended(back.ID); back.State != jobFailed || back.Problems[0].Code != nodelink.CodeExplorerStale {
		t.Errorf("the undo ended as %+v", back)
	}
	if left := b.left(""); len(left) != 1 {
		t.Errorf("%q is there", left)
	}
}

func TestAJobFromBeforeAnUpdateGoesOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("a.txt")
	b.works()()
	id := b.start(jobDelete, "a.txt").ID
	if err := os.WriteFile(filepath.Join(b.state, storeFolder, id+itemsEnd), []byte(`[{"placeId":"home","path":"a.txt"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	b.works()
	if told := b.ended(id); told.State != jobDone || told.DoneFiles != 1 {
		t.Errorf("the job ended as %+v", told)
	}
}
