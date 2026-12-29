//go:build darwin || linux

package git

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func (b *bench) snapshot(baseline Baseline) Snapshot {
	b.t.Helper()
	taken, err := b.program.Snapshot(b.t.Context(), b.directory, baseline)
	if err != nil {
		b.t.Fatalf("snapshot: %v", explained(err))
	}
	return taken
}

func (b *bench) expectBetween(baseline Baseline, from, to Snapshot, wanted ...string) {
	b.t.Helper()
	changes, err := b.program.Between(b.t.Context(), b.directory, baseline, from, to)
	if err != nil {
		b.t.Fatalf("between: %v", explained(err))
	}
	var found []string
	for _, file := range changes.Files {
		found = append(found, told(file))
	}
	if !slices.Equal(found, wanted) {
		b.t.Fatalf("found\n%s\nwanted\n%s", strings.Join(found, "\n"), strings.Join(wanted, "\n"))
	}
}

func (b *bench) diffBetween(baseline Baseline, from, to Snapshot, path, movedFrom string) string {
	b.t.Helper()
	lines, err := b.program.DiffBetween(b.t.Context(), b.directory, baseline, from, to, path, movedFrom)
	if err != nil {
		b.t.Fatalf("diff: %v", explained(err))
	}
	return strings.Join(lines, "\n")
}

func TestSnapshotsTellTheTurnsApart(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{
		"a.txt": "one\ntwo\n", "gone.txt": "one\n", "old.txt": "enough text\nto know\nthe file again\n", ".gitignore": "secret.txt\n",
	})
	b.write("before.txt", "the owner was here\n")
	baseline := b.begin()
	before := fingerprint(t, filepath.Join(b.folder, ".git"))
	b.write("a.txt", "one\ntwo\nthree\n")
	b.write("new.txt", "first\n")
	b.write("secret.txt", "key\n")
	first := b.snapshot(baseline)
	b.write("new.txt", "second\n")
	b.remove("gone.txt")
	b.move("old.txt", "moved.txt")
	second := b.snapshot(baseline)
	b.write("a.txt", "one\ntwo\n")
	third := b.snapshot(baseline)

	b.expectBetween(baseline, baseline.Snapshot(), first, "changed a.txt +1 -0", "created new.txt +1 -0")
	b.expectBetween(baseline, first, second, "deleted gone.txt +0 -1", "moved moved.txt +0 -0 from old.txt", "changed new.txt +1 -1")
	b.expectBetween(baseline, second, third, "changed a.txt +0 -1")
	b.expectBetween(baseline, baseline.Snapshot(), third, "deleted gone.txt +0 -1", "moved moved.txt +0 -0 from old.txt", "created new.txt +1 -0")
	if diff := b.diffBetween(baseline, first, second, "new.txt", ""); diff != "@@ -1 +1 @@\n-first\n+second" {
		t.Fatalf("the diff of the second turn is %q", diff)
	}
	if diff := b.diffBetween(baseline, first, second, "moved.txt", "old.txt"); diff != "" {
		t.Fatalf("a file that was only moved has the diff %q", diff)
	}
	if diff := b.diffBetween(baseline, first, second, "a.txt", ""); diff != "" {
		t.Fatalf("a file that the turn left alone has the diff %q", diff)
	}
	if again := b.snapshot(baseline); again.Tree != third.Tree {
		t.Fatal("a folder that did not change has another state")
	}
	b.expect(baseline, "deleted gone.txt +0 -1", "moved moved.txt +0 -0 from old.txt", "created new.txt +1 -0")
	if after := withoutDatesOfObjects(fingerprint(t, filepath.Join(b.folder, ".git"))); !maps.Equal(withoutDatesOfObjects(before), after) {
		t.Fatalf("the repository of the owner was changed: %v then %v", before, after)
	}
}

func withoutDatesOfObjects(prints map[string]string) map[string]string {
	for path, print := range prints {
		if parts := strings.Fields(print); strings.Contains(path, "/.git/objects/") {
			parts[1] = ""
			prints[path] = strings.Join(parts, " ")
		}
	}
	return prints
}

func TestSnapshotsOfAFolderInsideTheRepository(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"in/a.txt": "one\n", "out.txt": "one\n"})
	baseline := b.beginIn(filepath.Join(b.folder, "in"))
	b.write("in/a.txt", "two\n")
	b.write("out.txt", "two\n")
	taken := b.snapshot(baseline)
	b.expectBetween(baseline, baseline.Snapshot(), taken, "changed a.txt +1 -1")
	if diff := b.diffBetween(baseline, baseline.Snapshot(), taken, "a.txt", ""); diff != "@@ -1 +1 @@\n-one\n+two" {
		t.Fatalf("the diff is %q", diff)
	}
}

func TestACommitDuringATurnIsNoChange(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	baseline := b.begin()
	b.write("a.txt", "two\n")
	first := b.snapshot(baseline)
	b.git(b.folder, "commit", "-qam", "second")
	second := b.snapshot(baseline)
	b.expectBetween(baseline, baseline.Snapshot(), first, "changed a.txt +1 -1")
	b.expectBetween(baseline, first, second)
}

func TestLargeFilesBetweenSnapshots(t *testing.T) {
	b := newBench(t)
	large := strings.Repeat("0123456789abcdef\n", FileLimit/16)
	b.repository(map[string]string{"tracked.txt": "small\n", "shrinks.txt": "small\n"})
	b.write("untouched.dat", large)
	b.write("touched.dat", large)
	b.write("gone.dat", large)
	b.write("shrinks.txt", large)
	baseline := b.begin()
	b.write("touched.dat", large+"more\n")
	b.remove("gone.dat")
	b.write("new.dat", large)
	b.write("tracked.txt", large)
	b.write("shrinks.txt", "small\n")
	first := b.snapshot(baseline)
	b.write("new.dat", "small\n")
	b.remove("tracked.txt")
	second := b.snapshot(baseline)
	b.expectBetween(baseline, baseline.Snapshot(), first,
		"deleted gone.dat +0 -0 large", "created new.dat +0 -0 large", "changed shrinks.txt +0 -0 large",
		"changed touched.dat +0 -0 large", "changed tracked.txt +0 -0 large")
	b.expectBetween(baseline, first, second, "changed new.dat +0 -0 large", "deleted tracked.txt +0 -0 large")
	if diff := b.diffBetween(baseline, first, second, "new.dat", ""); diff != "" {
		t.Fatalf("a large file has a diff of %d bytes", len(diff))
	}
}

func TestPruningKeepsWhatIsStillShown(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.write("mine.txt", "of the owner\n")
	baseline := b.begin()
	b.write("dropped.txt", strings.Repeat("only in the first state\n", 1000))
	first := b.snapshot(baseline)
	b.remove("dropped.txt")
	b.write("a.txt", "two\n")
	second := b.snapshot(baseline)
	b.write("a.txt", "three\n")
	third := b.snapshot(baseline)
	before, err := Stored(b.directory)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.program.Prune(t.Context(), b.directory, baseline, []string{second.Tree, third.Tree}); err != nil {
		t.Fatal(explained(err))
	}
	after, err := Stored(b.directory)
	if err != nil || after >= before {
		t.Fatalf("%d bytes are left of %d, %v", after, before, err)
	}
	b.expectBetween(baseline, second, third, "changed a.txt +1 -1")
	b.expectBetween(baseline, baseline.Snapshot(), third, "changed a.txt +1 -1")
	if diff := b.diffBetween(baseline, second, third, "a.txt", ""); diff != "@@ -1 +1 @@\n-two\n+three" {
		t.Fatalf("the diff is %q", diff)
	}
	if _, err := b.program.Between(t.Context(), b.directory, baseline, first, second); err == nil {
		t.Fatal("a state that was removed can still be compared")
	}
	b.write("mine.txt", "of the agent\n")
	b.expect(baseline, "changed a.txt +1 -1", "changed mine.txt +1 -1")
}

func TestASnapshotGoesOnAfterOneThatWasCutOff(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	baseline := b.begin()
	b.snapshot(baseline)
	b.write("a.txt", "two\n")
	if err := os.WriteFile(filepath.Join(b.directory, snapshotsName+lockEnding), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	b.expectBetween(baseline, baseline.Snapshot(), b.snapshot(baseline), "changed a.txt +1 -1")
}

func TestAChangeIsSeenAlsoWhenTheClockWentBack(t *testing.T) {
	const back = 900 * time.Millisecond
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "new\n"})
	baseline := b.begin()
	settings, err := os.OpenFile(filepath.Join(b.directory, "config"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = settings.WriteString("[core]\ntrustctime = false\n")
	if err := errors.Join(err, settings.Close()); err != nil {
		t.Fatal(err)
	}
	date := func(path string, at time.Time) {
		t.Helper()
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	file, index := filepath.Join(b.folder, "a.txt"), filepath.Join(b.directory, snapshotsName)
	late := time.Now().Add(-time.Hour).Truncate(time.Second).Add(950 * time.Millisecond)

	b.write("a.txt", "one\n")
	date(file, late)
	first := b.snapshot(baseline)
	details, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	date(index, late.Add(back-time.Since(details.ModTime())))
	b.write("a.txt", "two\n")
	date(file, late)
	b.expectBetween(baseline, first, b.snapshot(baseline), "changed a.txt +1 -1")
}

func TestRepositoriesInsideAreNamedBesideASnapshot(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	baseline := b.begin()
	b.write("inner/b.txt", "one\n")
	b.git(filepath.Join(b.folder, "inner"), "init", "-q")
	if taken := b.snapshot(baseline); !slices.Equal(taken.Nested, []string{"inner"}) || taken.Tree != baseline.Tree {
		t.Fatalf("the snapshot is %+v", taken)
	}
}
