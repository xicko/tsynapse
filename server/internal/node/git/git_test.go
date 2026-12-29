//go:build darwin || linux

package git

import (
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

func TestChangesNameEveryFileThatIsDifferent(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{
		"kept.txt": "same\n", "changed.txt": "one\ntwo\nthree\n", "gone.txt": "a\nb\n",
		"old/name.txt": "a long enough text\nto know it again\nafter a move\n", ".gitignore": "secret/\n*.log\n",
	})
	b.write("before.txt", "the owner wrote this\n")
	b.write("changed.txt", "one\ntwo and a half\nthree\n")
	baseline := b.begin()
	b.expect(baseline)

	b.write("changed.txt", "one\ntwo and a half\nthree\nfour\n")
	b.write("before.txt", "the owner wrote this\nthe agent wrote this\n")
	b.write("new/file.txt", "1\n2\n3\n")
	b.write("empty.txt", "")
	b.write("secret/key.txt", "nobody sees this\n")
	b.write("debug.log", "nobody sees this\n")
	b.remove("gone.txt")
	b.move("old/name.txt", "young/name.txt")
	b.expect(baseline,
		"changed before.txt +1 -0",
		"changed changed.txt +1 -0",
		"created empty.txt +0 -0",
		"deleted gone.txt +0 -2",
		"created new/file.txt +3 -0",
		"moved young/name.txt +0 -0 from old/name.txt",
	)

	b.git(b.folder, "add", "-A")
	b.git(b.folder, "commit", "-q", "-m", "the agent commits")
	if found := len(b.changes(baseline).Files); found != 6 {
		t.Fatalf("a commit of the agent left %d changes", found)
	}
}

func TestDiffShowsOneFile(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\ntwo\nthree\n", "old.txt": "first line\nsecond line\nthird line\nfourth line\n", ".gitignore": "secret.txt\n"})
	baseline := b.begin()
	b.write("a.txt", "one\n2\nthree")
	b.write("new.txt", "diff --git a/x b/x\n@@ no place\n")
	b.write("secret.txt", "hidden\n")
	b.move("old.txt", "moved.txt")
	b.write("moved.txt", "first line\nsecond line\nthird line\nfourth line\nfifth line\n")

	for _, one := range []struct{ path, from, wanted string }{
		{"a.txt", "", "@@ -1,3 +1,3 @@\n one\n-two\n-three\n+2\n+three\n\\ No newline at end of file"},
		{"new.txt", "", "@@ -0,0 +1,2 @@\n+diff --git a/x b/x\n+@@ no place"},
		{"moved.txt", "old.txt", "@@ -2,3 +2,4 @@ first line\n second line\n third line\n fourth line\n+fifth line"},
		{"secret.txt", "", ""},
		{"missing.txt", "", ""},
	} {
		if found := b.diff(baseline, one.path, one.from); found != one.wanted {
			t.Errorf("%s: found\n%s\nwanted\n%s", one.path, found, one.wanted)
		}
	}
	for _, path := range []string{"", ".", "..", "../state/HEAD", "/etc/hosts", "a.txt/../../x"} {
		if _, err := b.program.Diff(t.Context(), b.directory, baseline, path, ""); !errors.Is(err, ErrPath) {
			t.Errorf("%q was not refused: %v", path, err)
		}
	}
}

func TestLinksAreNotFollowed(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	baseline := b.begin()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("hidden\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, goal := range map[string]string{"file": filepath.Join(outside, "secret.txt"), "folder": outside} {
		if err := os.Symlink(goal, filepath.Join(b.folder, name)); err != nil {
			t.Fatal(err)
		}
	}
	if found := b.diff(baseline, "file", ""); strings.Contains(found, "hidden") || !strings.Contains(found, outside) {
		t.Errorf("a link gives %q", found)
	}
	if found, err := b.program.Diff(t.Context(), b.directory, baseline, "folder/secret.txt", ""); strings.Contains(strings.Join(found, "\n"), "hidden") {
		t.Errorf("a file behind a link gives %q, %v", found, err)
	}
}

func TestOddNamesStayWhole(t *testing.T) {
	b := newBench(t)
	b.repository(nil)
	baseline := b.begin()
	names := []string{"--output=x", ":(glob)*", " space ", "tab\there", "line\nbreak", "quo\"te", "[a]*", "ünï.txt"}
	for _, name := range names {
		b.write(name, "text\n")
	}
	found := map[string]bool{}
	for _, file := range b.changes(baseline).Files {
		found[file.Path] = true
	}
	for _, name := range names {
		if !found[name] {
			t.Errorf("%q is missing in %v", name, found)
		}
		if diff := b.diff(baseline, name, ""); diff != "@@ -0,0 +1 @@\n+text" {
			t.Errorf("%q has the diff %q", name, diff)
		}
	}
}

func TestTheRepositoryStaysAsItWas(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", "sub/b.txt": "two\n"})
	b.write("a.txt", "one\nstaged\n")
	b.git(b.folder, "add", "a.txt")
	b.write("a.txt", "one\nstaged\nnot staged\n")
	b.write("new.txt", "untracked\n")
	before := fingerprint(t, b.folder)

	baseline := b.beginIn(filepath.Join(b.folder, "sub"))
	b.changes(baseline)
	b.diff(baseline, "b.txt", "")
	baseline = b.begin()
	b.changes(baseline)
	b.diff(baseline, "a.txt", "")

	if after := fingerprint(t, b.folder); !maps.Equal(before, after) {
		t.Fatalf("the folder was changed: %v then %v", before, after)
	}
}

func TestNothingOfTheRepositoryRuns(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", "b.bin": "two\n"})
	trap := filepath.Join(b.home, "trap")
	sprung := filepath.Join(b.home, "sprung")
	script := "#!/bin/sh\necho \"$0 $*\" >> '" + sprung + "'\ncat\n"
	hooks := filepath.Join(b.folder, ".git", "hooks")
	names := []string{trap}
	for _, hook := range []string{"post-index-change", "pre-commit", "post-checkout", "reference-transaction", "fsmonitor-watchman", "query-watchman"} {
		names = append(names, filepath.Join(hooks, hook))
	}
	if err := os.MkdirAll(hooks, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if err := executabletest.WriteFile(name, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b.write(".gitattributes", "* filter=trap diff=trap merge=trap\n")
	settings := "\n[core]\n\tfsmonitor = " + trap + "\n\tpager = " + trap + "\n\teditor = " + trap + "\n\tsshCommand = " + trap +
		"\n\taskPass = " + trap + "\n\thooksPath = " + hooks +
		"\n[filter \"trap\"]\n\tclean = " + trap + "\n\tsmudge = " + trap + "\n\tprocess = " + trap + "\n\trequired = true" +
		"\n[diff]\n\texternal = " + trap + "\n[diff \"trap\"]\n\tcommand = " + trap + "\n\ttextconv = " + trap +
		"\n[credential]\n\thelper = " + trap + "\n[pager]\n\tdiff-index = " + trap + "\n\tls-files = " + trap +
		"\n[alias]\n\tls-files = !" + trap + "\n[include]\n\tpath = " + filepath.Join(b.home, "more") + "\n"
	for _, place := range []string{filepath.Join(b.folder, ".git", "config"), filepath.Join(b.home, ".gitconfig")} {
		file, err := os.OpenFile(place, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		_, err = file.WriteString(settings)
		if err := errors.Join(err, file.Close()); err != nil {
			t.Fatal(err)
		}
	}
	b.write("a.txt", "one\nbefore\n")
	baseline := b.begin()
	b.write("a.txt", "one\nbefore\nafter\n")
	b.write("new.txt", "new\n")
	b.expect(baseline, "changed a.txt +1 -0", "created new.txt +1 -0")
	b.diff(baseline, "a.txt", "")
	b.diff(baseline, "new.txt", "")
	if ran, err := os.ReadFile(sprung); err == nil {
		t.Fatalf("something of the repository ran:\n%s", ran)
	}
	ordinary := exec.CommandContext(t.Context(), b.path, "add", "-A")
	ordinary.Dir, ordinary.Env = b.folder, b.environment()
	_ = ordinary.Run()
	if _, err := os.Stat(sprung); err != nil {
		t.Fatalf("the traps of this test do not work: %v", err)
	}
}

func TestARepositoryWithoutACommit(t *testing.T) {
	b := newBench(t)
	b.git(b.folder, "init", "-q")
	b.write("before.txt", "one\n")
	baseline := b.begin()
	b.expect(baseline)
	b.write("before.txt", "one\ntwo\n")
	b.write("after.txt", "one\n")
	b.expect(baseline, "created after.txt +1 -0", "changed before.txt +1 -0")
}

func TestAFolderInsideTheRepository(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"top.txt": "one\n", "deep/er/file.txt": "one\n", ".gitignore": "out/\n"})
	b.write("out/file.txt", "ignored\n")
	folder := filepath.Join(b.folder, "deep", "er")
	baseline := b.beginIn(folder)
	b.write("top.txt", "one\ntwo\n")
	b.write("deep/er/file.txt", "one\ntwo\n")
	b.write("deep/er/new.txt", "one\n")
	b.expect(baseline, "changed file.txt +1 -0", "created new.txt +1 -0")
	if diff := b.diff(baseline, "new.txt", ""); diff != "@@ -0,0 +1 @@\n+one" {
		t.Fatalf("the diff is %q", diff)
	}
	if _, err := b.program.Begin(t.Context(), b.directory, filepath.Join(b.folder, "out")); !errors.Is(err, ErrIgnored) {
		t.Fatalf("an ignored folder gave %v", err)
	}
}

func TestFoldersWithoutARepository(t *testing.T) {
	b := newBench(t)
	if _, err := b.program.Begin(t.Context(), b.directory, b.folder); !errors.Is(err, ErrNoRepository) {
		t.Fatalf("a plain folder gave %v", err)
	}
	b.git(b.folder, "init", "-q", "--bare")
	if _, err := b.program.Begin(t.Context(), b.directory, b.folder); !errors.Is(err, ErrNoRepository) {
		t.Fatalf("a bare repository gave %v", err)
	}
}

func TestLargeFilesAreNamedAndNotRead(t *testing.T) {
	b := newBench(t)
	large := strings.Repeat("0123456789abcdef\n", FileLimit/16)
	b.repository(map[string]string{"tracked.txt": "small\n"})
	b.write("untouched.dat", large)
	b.write("touched.dat", large)
	b.write("gone.dat", large)
	b.write("tracked.txt", large)
	baseline := b.begin()
	b.expect(baseline)
	b.write("touched.dat", large+"more\n")
	b.remove("gone.dat")
	b.write("new.dat", large)
	b.expect(baseline, "deleted gone.dat +0 -0 large", "created new.dat +0 -0 large", "changed touched.dat +0 -0 large")
	if diff := b.diff(baseline, "new.dat", ""); diff != "" {
		t.Fatalf("a large file has a diff of %d bytes", len(diff))
	}
}

func TestOtherRepositoriesInsideAreLeftAlone(t *testing.T) {
	b := newBench(t)
	other := newBench(t)
	other.repository(map[string]string{"module.txt": "one\n"})
	b.repository(map[string]string{"a.txt": "one\n"})
	b.git(b.folder, "-c", "protocol.file.allow=always", "submodule", "add", "-q", other.folder, "module")
	b.git(b.folder, "commit", "-q", "-m", "a submodule")
	nested := filepath.Join(b.folder, "nested")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	b.git(nested, "init", "-q")
	b.write("nested/file.txt", "one\n")
	baseline := b.begin()
	b.write("module/module.txt", "one\ntwo\n")
	b.write("module/new.txt", "one\n")
	b.write("nested/file.txt", "one\ntwo\n")
	b.expect(baseline)
	if nested := b.changes(baseline).Nested; len(nested) != 1 || nested[0] != "nested" {
		t.Fatalf("the nested repositories are %v", nested)
	}
	b.git(filepath.Join(b.folder, "module"), "add", "-A")
	b.git(filepath.Join(b.folder, "module"), "commit", "-q", "-m", "inside")
	b.expect(baseline, "changed module +1 -1")
}

func TestAConflictIsPartOfTheBeginning(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"in/a.txt": "one\n", "b.txt": "one\n"})
	b.git(b.folder, "checkout", "-q", "-b", "other")
	b.write("in/a.txt", "other\n")
	b.write("b.txt", "other\n")
	b.git(b.folder, "commit", "-qam", "other")
	b.git(b.folder, "checkout", "-q", "main")
	b.write("in/a.txt", "main\n")
	b.write("b.txt", "main\n")
	b.git(b.folder, "commit", "-qam", "main")
	b.git(b.folder, "-c", "alias.try=!git merge -q other || true", "try")
	for _, folder := range []string{b.folder, filepath.Join(b.folder, "in")} {
		baseline := b.beginIn(folder)
		b.expect(baseline)
	}
	baseline := b.begin()
	b.write("in/a.txt", "both\n")
	b.expect(baseline, "changed in/a.txt +1 -5")
}

func TestUnusualRepositories(t *testing.T) {
	for name, make := range map[string]func(b *bench){
		"longer hashes": func(b *bench) { b.git(b.folder, "init", "-q", "--object-format=sha256") },
		"split index": func(b *bench) {
			b.git(b.folder, "init", "-q")
			b.git(b.folder, "config", "core.splitIndex", "true")
		},
		"other line ends": func(b *bench) {
			b.git(b.folder, "init", "-q")
			b.git(b.folder, "config", "core.autocrlf", "true")
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			make(b)
			b.write("a.txt", "one\r\ntwo\r\n")
			b.git(b.folder, "add", "-A")
			b.git(b.folder, "commit", "-q", "-m", "first")
			b.write("b.txt", "one\n")
			baseline := b.begin()
			b.expect(baseline)
			b.write("a.txt", "one\r\ntwo\r\nthree\r\n")
			b.write("c.txt", "one\n")
			b.expect(baseline, "changed a.txt +1 -0", "created c.txt +1 -0")
		})
	}
}

func TestAWorktreeOfTheOwner(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	worktree := filepath.Join(filepath.Dir(b.folder), "tree")
	b.git(b.folder, "worktree", "add", "-q", "-b", "side", worktree)
	baseline := b.beginIn(worktree)
	if err := os.WriteFile(filepath.Join(worktree, "a.txt"), []byte("two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.expect(baseline, "changed a.txt +1 -1")
}

func TestWhatTheOwnerIgnoresEverywhere(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	for path, content := range map[string]string{
		filepath.Join(b.home, ".config", "git", "ignore"):  "usual.txt\n",
		filepath.Join(b.folder, ".git", "info", "exclude"): "local.txt\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	baseline := b.begin()
	b.write("usual.txt", "one\n")
	b.write("local.txt", "one\n")
	b.expect(baseline)
	if err := os.WriteFile(filepath.Join(b.home, "mine"), []byte("mine.txt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.git(b.folder, "config", "core.excludesFile", "~/mine")
	b.write("mine.txt", "one\n")
	b.expect(b.begin())
}

func TestAChangeInTheSameMomentIsSeen(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	details, err := os.Stat(filepath.Join(b.folder, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{filepath.Join(b.folder, ".git", "index")} {
		if err := os.Chtimes(name, details.ModTime(), details.ModTime()); err != nil {
			t.Fatal(err)
		}
	}
	baseline := b.begin()
	b.write("a.txt", "two\n")
	if err := os.Chtimes(filepath.Join(b.folder, "a.txt"), time.Time{}, details.ModTime()); err != nil {
		t.Fatal(err)
	}
	b.expect(baseline, "changed a.txt +1 -1")
}

func TestAnAnswerOfGitCountsAlsoWhenItsOutputStaysOpen(t *testing.T) {
	t.Parallel()
	standIn := filepath.Join(t.TempDir(), "git")
	if err := executabletest.WriteFile(standIn, []byte("#!/bin/sh\nsleep 15 &\necho answered\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	answer, err := New(standIn, nil).read(t.Context(), call{folder: t.TempDir(), arguments: []string{"push"}})
	if err != nil || string(answer) != "answered\n" {
		t.Fatalf("the answer is %q, %v", answer, err)
	}
}
