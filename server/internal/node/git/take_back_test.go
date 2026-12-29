//go:build darwin || linux

package git

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func (b *bench) plan(baseline Baseline, from Snapshot, to *Snapshot) Return {
	b.t.Helper()
	plan, err := b.program.PlanReturn(b.t.Context(), b.directory, baseline, Turned{From: from, To: to})
	if err != nil {
		b.t.Fatalf("plan: %v", explained(err))
	}
	return plan
}

func (b *bench) takeBack(baseline Baseline, from, to Snapshot, wantedStays ...string) Snapshot {
	b.t.Helper()
	plan := b.plan(baseline, from, &to)
	names := map[Reason]string{TooLarge: "large", OwnRepository: "nested", ChangedLater: "later", InTheWay: "in the way"}
	var stays []string
	for _, staying := range plan.Stays {
		stays = append(stays, fmt.Sprintf("%s %s", staying.Path, names[staying.Why]))
	}
	if !slices.Equal(stays, wantedStays) {
		b.t.Fatalf("%q stay instead of %q", stays, wantedStays)
	}
	if err := b.program.Return(b.t.Context(), b.directory, baseline, plan); err != nil {
		b.t.Fatalf("return: %v", explained(err))
	}
	after := b.snapshot(baseline)
	b.expectBetween(baseline, plan.Wanted, after)
	return after
}

func (b *bench) contents() map[string]string {
	b.t.Helper()
	found := map[string]string{}
	for path, print := range fingerprint(b.t, b.folder) {
		relative, err := filepath.Rel(b.folder, path)
		if err != nil {
			b.t.Fatal(err)
		}
		parts := strings.Fields(print)
		switch {
		case relative == "." || strings.HasPrefix(relative+"/", ".git/") || strings.HasPrefix(print, "d"):
		case strings.HasPrefix(print, "L"):
			found[relative], err = os.Readlink(path)
			if err != nil {
				b.t.Fatal(err)
			}
		default:
			found[relative] = parts[0][3:4] + " " + parts[2]
		}
	}
	return found
}

func (b *bench) expectContents(what string, wanted map[string]string) {
	b.t.Helper()
	if found := b.contents(); !maps.Equal(found, wanted) {
		b.t.Fatalf("%s the folder holds\n%v\ninstead of\n%v", what, found, wanted)
	}
}

func TestATurnIsTakenBackAndBroughtAgain(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{
		"a.txt": "one\ntwo\n", "gone.txt": "one\n", "old.txt": "enough text\nto know\nthe file again\n",
		"folder/x.txt": "one\n", "plain": "one\n", "run.sh": "echo\n", ".gitignore": "secret.txt\n",
	})
	if err := os.Chmod(filepath.Join(b.folder, "run.sh"), 0o700); err != nil {
		t.Fatal(err)
	}
	b.write("mine.txt", "not committed\n")
	b.write("secret.txt", "key\n")
	baseline := b.begin()
	from := b.snapshot(baseline)
	before := b.contents()
	b.write("a.txt", "one\nthree\n")
	b.write("mine.txt", "of the agent\n")
	b.write("deep/new/file.txt", "first\n")
	b.remove("gone.txt")
	b.move("old.txt", "moved.txt")
	b.remove("folder")
	b.write("folder", "a file now\n")
	b.remove("plain")
	b.write("plain/inside.txt", "a folder now\n")
	b.remove("run.sh")
	if err := os.Symlink("a.txt", filepath.Join(b.folder, "run.sh")); err != nil {
		t.Fatal(err)
	}
	to := b.snapshot(baseline)
	b.write("secret.txt", "another key\n")
	after := b.contents()
	owner := withoutDatesOfObjects(fingerprint(t, filepath.Join(b.folder, ".git")))

	restored := b.takeBack(baseline, from, to)
	b.write("secret.txt", "key\n")
	b.expectContents("after the turn was taken back", before)
	if _, err := os.Lstat(filepath.Join(b.folder, "deep")); !os.IsNotExist(err) {
		t.Fatalf("an empty folder of the turn stays: %v", err)
	}
	b.write("secret.txt", "another key\n")
	b.takeBack(baseline, to, restored)
	b.expectContents("after it was brought again", after)
	if now := withoutDatesOfObjects(fingerprint(t, filepath.Join(b.folder, ".git"))); !maps.Equal(owner, now) {
		t.Fatalf("the repository of the owner was changed: %v then %v", owner, now)
	}
}

func TestWhatChangedAfterTheTurnStays(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"both.txt": "one\n", "turn.txt": "one\n", "later.txt": "one\n", "again.txt": "one\n", "gone.txt": "one\n"})
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.write("both.txt", "of the agent\n")
	b.write("turn.txt", "of the agent\n")
	b.write("again.txt", "of the agent\n")
	b.remove("gone.txt")
	to := b.snapshot(baseline)
	b.write("both.txt", "of the owner\n")
	b.write("later.txt", "of the owner\n")
	b.write("again.txt", "one\n")
	b.write("gone.txt", "of the owner\n")
	wanted := b.contents()
	b.takeBack(baseline, from, to, "both.txt later", "gone.txt later")
	b.write("turn.txt", "of the agent\n")
	b.expectContents("apart from the file of the turn", wanted)
	b.takeBack(baseline, from, to, "both.txt later", "gone.txt later")
	if content, err := os.ReadFile(filepath.Join(b.folder, "turn.txt")); err != nil || string(content) != "one\n" {
		t.Fatalf("the file of the turn holds %q, %v", content, err)
	}
	if plan := b.plan(baseline, from, &to); !plan.IsNothing() {
		t.Fatalf("a turn that was taken back still wants %+v", plan)
	}
}

func TestLargeAndNestedAndIgnoredFilesStay(t *testing.T) {
	b := newBench(t)
	large := strings.Repeat("0123456789abcdef\n", FileLimit/16)
	b.repository(map[string]string{"grows.txt": "small\n", "ignored.txt": "one\n", "a.txt": "one\n"})
	b.write("shrinks.dat", large)
	b.write("gone.dat", large)
	b.write("untouched.dat", large)
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.write("grows.txt", large)
	b.write("shrinks.dat", "small\n")
	b.remove("gone.dat")
	b.write("new.dat", large)
	b.write("a.txt", "two\n")
	b.remove("ignored.txt")
	b.write("inner/b.txt", "one\n")
	b.git(filepath.Join(b.folder, "inner"), "init", "-q")
	to := b.snapshot(baseline)
	b.write(".gitignore", "ignored.txt\n")
	b.write("ignored.txt", "written after the turn\n")
	wanted := b.contents()
	b.takeBack(baseline, from, to, "gone.dat large", "grows.txt large", "ignored.txt in the way", "new.dat large", "shrinks.dat large")
	b.write("a.txt", "two\n")
	b.expectContents("apart from the small file", wanted)
}

func TestNothingIsWrittenWhenAFileChangedSinceTheLook(t *testing.T) {
	for name, change := range map[string]func(b *bench){
		"a file of the turn":       func(b *bench) { b.write("b.txt", "of the owner\n") },
		"a file that was deleted":  func(b *bench) { b.write("gone.txt", "of the owner\n") },
		"a folder that was a file": func(b *bench) { b.remove("b.txt"); b.write("b.txt/c.txt", "of the owner\n") },
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.repository(map[string]string{"a.txt": "one\n", "b.txt": "one\n", "gone.txt": "one\n"})
			baseline := b.begin()
			from := b.snapshot(baseline)
			b.write("a.txt", "two\n")
			b.write("b.txt", "two\n")
			b.remove("gone.txt")
			to := b.snapshot(baseline)
			plan := b.plan(baseline, from, &to)
			change(b)
			wanted := b.contents()
			if err := b.program.Return(t.Context(), b.directory, baseline, plan); !errors.Is(err, ErrChangedSince) {
				t.Fatalf("the return gives %v", err)
			}
			b.expectContents("after the refusal", wanted)
			b.takeBack(baseline, from, to, map[string][]string{
				"a file of the turn": {"b.txt later"}, "a file that was deleted": {"gone.txt later"}, "a folder that was a file": {"b.txt later"},
			}[name]...)
		})
	}
}

func TestAStateThatIsNotCompleteIsNotPutBack(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.write("a.txt", "not committed\n")
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.write("a.txt", "two\n")
	to := b.snapshot(baseline)
	inside := b.program.following(b.directory, baseline)
	steps, err := inside.between(t.Context(), from.Tree, to.Tree)
	if err != nil || len(steps) != 1 {
		t.Fatalf("the turn changed %v, %v", steps, err)
	}
	content := steps[0].was.content
	if err := os.Remove(filepath.Join(b.directory, "objects", content[:2], content[2:])); err != nil {
		t.Fatal(err)
	}
	if _, err := b.program.PlanReturn(t.Context(), b.directory, baseline, Turned{From: from, To: &to}); !errors.Is(err, ErrStateGone) {
		t.Fatalf("the plan gives %v", err)
	}
}

func TestOnlyTheFolderOfTheSessionIsPutBack(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"in/a.txt": "one\n", "out.txt": "one\n"})
	baseline := b.beginIn(filepath.Join(b.folder, "in"))
	from := b.snapshot(baseline)
	b.write("in/a.txt", "two\n")
	b.write("in/both.txt", "two\n")
	b.write("out.txt", "two\n")
	to := b.snapshot(baseline)
	b.write("in/both.txt", "three\n")
	wanted := b.contents()
	b.takeBack(baseline, from, to, "both.txt later")
	b.write("in/a.txt", "two\n")
	b.expectContents("apart from the file in the folder", wanted)
}

func TestCommitsOfATurnAreCounted(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	remote := filepath.Join(b.home, "remote.git")
	b.git(b.home, "init", "-q", "--bare", remote)
	b.git(b.folder, "remote", "add", "origin", remote)
	baseline := b.begin()
	b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "second")
	b.git(b.folder, "push", "-q", "origin", "main")
	between := b.snapshot(baseline)
	b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "third")
	now := b.snapshot(baseline)
	for _, one := range []struct {
		from   Snapshot
		wanted Commits
	}{{baseline.Snapshot(), Commits{Made: 2, Pushed: 1}}, {between, Commits{Made: 1}}, {now, Commits{}}, {Snapshot{}, Commits{}}} {
		if found, err := b.program.commitsBetween(t.Context(), b.folder, one.from, now); err != nil || !reflect.DeepEqual(found, one.wanted) {
			t.Errorf("since %+v the commits are %+v, %v", one.from, found, err)
		}
	}
}

func TestWhatCameFromElsewhereStays(t *testing.T) {
	const first, last = "first\n", "last\n"
	middle := strings.Repeat("the same\n", 10)
	for name, one := range map[string]struct {
		join func(b *bench)
		made int64
	}{
		"a merge": {func(b *bench) {
			b.git(b.folder, "commit", "-qam", "mine")
			b.git(b.folder, "merge", "-q", "--no-edit", "elsewhere")
		}, 2},
		"a rebase": {func(b *bench) {
			b.git(b.folder, "commit", "-qam", "mine")
			b.git(b.folder, "rebase", "-q", "elsewhere")
			b.git(b.folder, "commit", "-q", "--amend", "-m", "mine again")
		}, 1},
		"another branch": {func(b *bench) {
			b.git(b.folder, "stash", "-q")
			b.git(b.folder, "switch", "-q", "--detach", "elsewhere")
			b.git(b.folder, "stash", "pop", "-q")
		}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.repository(map[string]string{"mine.txt": "one\n", "both.txt": first + middle + last, "theirs.txt": "one\n", "gone.txt": "one\n"})
			b.elsewhere(map[string]string{"both.txt": first + middle + "theirs\n", "theirs.txt": "two\n", "new.txt": "two\n", "gone.txt": ""})
			baseline := b.begin()
			from := b.snapshot(baseline)
			b.write("mine.txt", "two\n")
			b.write("both.txt", "mine\n"+middle+last)
			one.join(b)
			to := b.snapshot(baseline)
			if plan := b.plan(baseline, from, &to); plan.Arrived != 4 || plan.Commits.Made != one.made {
				t.Fatalf("%d files arrived and %d commits were made", plan.Arrived, plan.Commits.Made)
			}
			wanted := b.contents()
			b.takeBack(baseline, from, to)
			if content, err := os.ReadFile(filepath.Join(b.folder, "mine.txt")); err != nil || string(content) != "one\n" {
				t.Fatalf("the file of the turn holds %q, %v", content, err)
			}
			b.write("mine.txt", "two\n")
			b.expectContents("apart from the file of the turn", wanted)
		})
	}
}

func TestWithoutAJournalEveryCommitBelongsToTheTurn(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.git(b.folder, "config", "core.logAllRefUpdates", "false")
	b.remove(".git/logs")
	baseline := b.begin()
	from := b.snapshot(baseline)
	b.write("a.txt", "two\n")
	b.git(b.folder, "commit", "-qam", "second")
	to := b.snapshot(baseline)
	if plan := b.plan(baseline, from, &to); plan.Arrived != 0 || plan.Commits.Made != 1 || plan.IsNothing() {
		t.Fatalf("the plan is %+v", plan)
	}
}

func TestSeveralTurnsAreTakenBackWithoutWhatHappenedBetweenThem(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", "both.txt": "one\n", "mine.txt": "one\n", "gone.txt": "one\n", "again.txt": "one\n"})
	baseline := b.begin()
	first := Turned{From: b.snapshot(baseline)}
	b.write("a.txt", "two\n")
	b.write("again.txt", "two\n")
	b.write("new.txt", "of the agent\n")
	first.To = new(b.snapshot(baseline))
	b.write("mine.txt", "of the owner\n")
	b.write("both.txt", "of the owner\n")
	second := Turned{From: b.snapshot(baseline)}
	b.write("a.txt", "three\n")
	b.write("both.txt", "of the agent\n")
	b.write("again.txt", "one\n")
	b.remove("gone.txt")
	second.To = new(b.snapshot(baseline))
	b.write("after.txt", "of the owner\n")

	plan, err := b.program.PlanReturn(t.Context(), b.directory, baseline, first, second)
	if err != nil {
		t.Fatalf("plan: %v", explained(err))
	}
	if !reflect.DeepEqual(plan.Stays, []Omitted{{Path: "both.txt", Why: ChangedLater}}) {
		t.Fatalf("%+v stay", plan.Stays)
	}
	if err := b.program.Return(t.Context(), b.directory, baseline, plan); err != nil {
		t.Fatalf("return: %v", explained(err))
	}
	for name, wanted := range map[string]string{
		"a.txt": "one\n", "gone.txt": "one\n", "again.txt": "one\n", "both.txt": "of the agent\n", "mine.txt": "of the owner\n", "after.txt": "of the owner\n",
	} {
		if content, err := os.ReadFile(filepath.Join(b.folder, name)); err != nil || string(content) != wanted {
			t.Errorf("%s holds %q, %v", name, content, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(b.folder, "new.txt")); !os.IsNotExist(err) {
		t.Errorf("a file of the first turn stays: %v", err)
	}
}
