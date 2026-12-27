//go:build darwin || linux

package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const longAgo = "2026-01-02T03:04:05Z"

func (b *bench) elsewhere(files map[string]string) string {
	b.t.Helper()
	place := filepath.Join(b.home, "elsewhere")
	if _, err := os.Stat(place); err != nil {
		b.git(b.folder, "worktree", "add", "-q", "-b", "elsewhere", place)
	}
	for path, content := range files {
		if content == "" {
			b.git(place, "rm", "-q", path)
			continue
		}
		b.write(filepath.Join("..", "home", "elsewhere", path), content)
	}
	b.git(place, "add", "-A")
	b.gitAt(longAgo, place, "commit", "-qm", "theirs")
	return place
}

func (b *bench) apart(baseline Baseline, from, to Snapshot) (Snapshot, int64) {
	b.t.Helper()
	tree, err := b.program.WithoutTheSession(b.t.Context(), b.directory, baseline, from, to.Commit)
	if err != nil {
		b.t.Fatalf("without the session: %v", explained(err))
	}
	apart, leftOut, err := b.program.Apart(b.t.Context(), b.directory, baseline, from, tree, to)
	if err != nil {
		b.t.Fatalf("apart: %v", explained(err))
	}
	return apart, leftOut
}

func TestOnlyTheWorkOfTheSessionIsShown(t *testing.T) {
	middle := strings.Repeat("the same\n", 10)
	const mine, theirs = "mine\n", "theirs\n"
	commit := func(b *bench) { b.git(b.folder, "add", "-A"); b.git(b.folder, "commit", "-qm", "mine") }
	for name, join := range map[string]func(b *bench, place string){
		"a merge": func(b *bench, _ string) { commit(b); b.git(b.folder, "merge", "-q", "--no-edit", "elsewhere") },
		"a rebase": func(b *bench, _ string) {
			commit(b)
			b.git(b.folder, "rebase", "-q", "elsewhere")
			b.git(b.folder, "commit", "-q", "--amend", "-m", "mine again")
		},
		"not committed": func(b *bench, _ string) {
			b.git(b.folder, "stash", "-q", "-u")
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
			b.git(b.folder, "stash", "pop", "-q")
		},
		"merged there": func(b *bench, place string) {
			commit(b)
			b.gitAt(longAgo, place, "merge", "-q", "--no-edit", "main")
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
		},
		"squashed there": func(b *bench, place string) {
			commit(b)
			b.git(place, "merge", "-q", "--squash", "main")
			b.gitAt(longAgo, place, "commit", "-qm", "all in one")
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
		},
		"changed there afterwards": func(b *bench, place string) {
			commit(b)
			b.gitAt(longAgo, place, "merge", "-q", "--no-edit", "main")
			b.elsewhere(map[string]string{"both.txt": mine + middle + "theirs again\n", "theirs.txt": "three\n"})
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.repository(map[string]string{"mine.txt": "one\n", "both.txt": "first\n" + middle + "last\n", "theirs.txt": "one\n", "gone.txt": "one\n"})
			baseline := b.begin()
			from := b.snapshot(baseline)
			place := b.elsewhere(map[string]string{"both.txt": "first\n" + middle + theirs, "theirs.txt": "two\n", "new.txt": "two\n", "gone.txt": ""})
			b.write("mine.txt", "two\n")
			b.write("own.txt", "new\n")
			b.write("both.txt", mine+middle+"last\n")
			join(b, place)
			to := b.snapshot(baseline)
			apart, leftOut := b.apart(baseline, from, to)
			if leftOut != 3 {
				t.Errorf("%d files are left out", leftOut)
			}
			b.expectBetween(baseline, apart, to, "changed both.txt +1 -1", "changed mine.txt +1 -1", "created own.txt +1 -0")
			if diff := b.diffBetween(baseline, apart, to, "both.txt", ""); !strings.HasPrefix(diff, "@@ -1,4 +1,4 @@\n-first\n+mine\n") || strings.Contains(diff, "theirs") {
				t.Errorf("the diff is %q", diff)
			}
		})
	}
}

func TestWhatBothChangedIsComparedWithTheirs(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", "b.txt": "one\n"})
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.elsewhere(map[string]string{"a.txt": "theirs\n", "b.txt": ""})
	b.write("a.txt", "mine\n")
	b.write("b.txt", "mine\n")
	b.git(b.folder, "commit", "-qam", "mine")
	b.git(b.folder, "merge", "-q", "--no-edit", "-s", "ours", "elsewhere")
	to := b.snapshot(baseline)
	apart, leftOut := b.apart(baseline, from, to)
	b.expectBetween(baseline, apart, to, "changed a.txt +1 -1", "created b.txt +1 -0")
	if leftOut != 0 {
		t.Fatalf("%d files are left out", leftOut)
	}
	if diff := b.diffBetween(baseline, apart, to, "a.txt", ""); diff != "@@ -1 +1 @@\n-theirs\n+mine" {
		t.Fatalf("the diff is %q", diff)
	}
}

func TestWorkFromBeforeTheTurnIsNotOfTheTurn(t *testing.T) {
	commit := func(b *bench) { b.git(b.folder, "commit", "-qam", "before") }
	for name, one := range map[string]struct {
		before func(b *bench)
		join   func(b *bench, place string)
	}{
		"merged there": {commit, func(b *bench, place string) {
			b.gitAt(longAgo, place, "merge", "-q", "--no-edit", "main")
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
		}},
		"rebased": {commit, func(b *bench, _ string) { b.git(b.folder, "rebase", "-q", "elsewhere") }},
		"rebased and merged there": {commit, func(b *bench, place string) {
			b.git(b.folder, "rebase", "-q", "elsewhere")
			b.gitAt(longAgo, place, "merge", "-q", "--no-ff", "--no-edit", "main")
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
		}},
		"committed later": {func(*bench) {}, func(b *bench, _ string) {
			commit(b)
			b.git(b.folder, "merge", "-q", "--no-edit", "elsewhere")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.repository(map[string]string{"a.txt": "one\n", "b.txt": "one\n"})
			baseline := b.begin()
			place := b.elsewhere(map[string]string{"b.txt": "two\n"})
			b.write("a.txt", "of the turn before\n")
			one.before(b)
			from := b.snapshot(baseline)
			one.join(b, place)
			to := b.snapshot(baseline)
			apart, leftOut := b.apart(baseline, from, to)
			b.expectBetween(baseline, apart, to)
			if leftOut != 1 {
				t.Fatalf("%d files are left out", leftOut)
			}
		})
	}
}

func TestSeveralBranchesFromElsewhere(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", "b.txt": "one\n", "mine.txt": "one\n"})
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.elsewhere(map[string]string{"a.txt": "two\n"})
	other := filepath.Join(b.home, "other")
	b.git(b.folder, "worktree", "add", "-q", "-b", "other", other)
	b.write(filepath.Join("..", "home", "other", "b.txt"), "two\n")
	b.gitAt(longAgo, other, "commit", "-qam", "theirs too")
	b.write("mine.txt", "two\n")
	b.git(b.folder, "commit", "-qam", "mine")
	b.git(b.folder, "merge", "-q", "--no-edit", "elsewhere")
	b.git(b.folder, "merge", "-q", "--no-edit", "other")
	to := b.snapshot(baseline)
	apart, leftOut := b.apart(baseline, from, to)
	b.expectBetween(baseline, apart, to, "changed mine.txt +1 -1")
	if leftOut != 2 {
		t.Fatalf("%d files are left out", leftOut)
	}
}

func TestLargeFilesFromElsewhereAreLeftOut(t *testing.T) {
	b := newBench(t)
	large := strings.Repeat("0123456789abcdef\n", FileLimit/16)
	b.repository(map[string]string{"grows.dat": "small\n", "in/a.txt": "one\n"})
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.elsewhere(map[string]string{"grows.dat": large, "new.dat": large})
	b.write("mine.dat", large)
	b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
	to := b.snapshot(baseline)
	apart, _ := b.apart(baseline, from, to)
	changes, err := b.program.Between(t.Context(), b.directory, baseline, apart, to)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range changes.Files {
		names = append(names, file.Path)
	}
	if !slices.Equal(names, []string{"mine.dat"}) {
		t.Fatalf("the changes are %q", names)
	}
}

func TestOnlyFilesInTheFolderOfTheSessionAreLeftOut(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"in/a.txt": "one\n", "in/b.txt": "one\n", "out.txt": "one\n"})
	baseline := b.beginIn(filepath.Join(b.folder, "in"))
	from := b.snapshot(baseline)
	b.elsewhere(map[string]string{"in/a.txt": "two\n", "out.txt": "two\n"})
	b.write("in/b.txt", "two\n")
	b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
	to := b.snapshot(baseline)
	apart, leftOut := b.apart(baseline, from, to)
	b.expectBetween(baseline, apart, to, "changed b.txt +1 -1")
	if leftOut != 1 {
		t.Fatalf("%d files are left out", leftOut)
	}
}
