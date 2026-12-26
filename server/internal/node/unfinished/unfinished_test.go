//go:build darwin || linux

package unfinished

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type bench struct {
	t    *testing.T
	base string
	path string
	at   time.Time
}

func newBench(t *testing.T) *bench {
	t.Helper()
	path, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is not installed")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b := &bench{t: t, base: base, path: path, at: time.Now().Add(-100 * time.Hour).Truncate(time.Second).UTC()}
	for _, folder := range []string{"home", "work", "elsewhere"} {
		if err := os.Mkdir(b.in(folder), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func (b *bench) in(name string) string { return filepath.Join(b.base, filepath.FromSlash(name)) }

func (b *bench) environment() []string {
	return []string{"HOME=" + b.in("home"), "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1"}
}

func (b *bench) git(folder string, arguments ...string) {
	b.t.Helper()
	command := exec.CommandContext(b.t.Context(), b.path, arguments...)
	command.Dir = b.in(folder)
	date := fmt.Sprintf("%d +0000", b.at.Unix())
	command.Env = append(b.environment(),
		"GIT_AUTHOR_NAME=Someone", "GIT_AUTHOR_EMAIL=someone@example.com", "GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_NAME=Someone", "GIT_COMMITTER_EMAIL=someone@example.com", "GIT_COMMITTER_DATE="+date)
	if output, err := command.CombinedOutput(); err != nil {
		b.t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
}

func (b *bench) write(name string, at time.Time) {
	b.t.Helper()
	if err := os.MkdirAll(filepath.Dir(b.in(name)), 0o700); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(b.in(name), []byte(name+at.String()+"\n"), 0o600); err != nil {
		b.t.Fatal(err)
	}
	if err := os.Chtimes(b.in(name), at, at); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) commit(folder, message string) {
	b.t.Helper()
	b.git(folder, "add", "-A")
	b.git(folder, "commit", "-q", "--allow-empty", "-m", message)
}

func (b *bench) repository(folder string) {
	b.t.Helper()
	b.git(".", "init", "-q", "-b", "main", b.in(folder))
	b.write(folder+"/a.txt", b.at)
	b.commit(folder, "first")
}

func (b *bench) pushed(folder string) {
	b.t.Helper()
	b.repository(folder)
	b.git(folder, "remote", "add", "origin", "https://example.com/someone/shop.git")
	b.git(folder, "update-ref", "refs/remotes/origin/main", "HEAD")
}

func (b *bench) look(ctx context.Context) nodelink.AgentUnfinished {
	work := b.in("work")
	return Search{
		Program: git.New(b.path, b.environment()), Roots: []string{work},
		Allowed: func(folder string) bool { return folder == work || strings.HasPrefix(folder, work+"/") },
	}.Look(ctx)
}

func (b *bench) shown(found nodelink.AgentUnfinished) []string {
	b.t.Helper()
	number := func(counted *int64) string {
		if counted == nil {
			return "?"
		}
		return fmt.Sprint(*counted)
	}
	var lines []string
	for _, work := range found.Work {
		name, _ := filepath.Rel(b.in("work"), work.Repository)
		line := name + ":"
		if work.Folder != "" {
			folder, _ := filepath.Rel(b.in("work"), work.Folder)
			line += " in " + folder
		}
		line += fmt.Sprintf(" on %q files %s commits %s after %s", work.Branch, number(work.Files), number(work.Commits), work.ChangedAt.Sub(b.at))
		if !work.HasRemote {
			line += " only here"
		}
		if work.WasPushed {
			line += " pushed once"
		}
		lines = append(lines, line)
	}
	return lines
}

func (b *bench) want(found nodelink.AgentUnfinished, wanted ...string) {
	b.t.Helper()
	if lines := b.shown(found); !slices.Equal(lines, wanted) {
		b.t.Errorf("the work is\n%s\nnot\n%s", strings.Join(lines, "\n"), strings.Join(wanted, "\n"))
	}
}

func TestOnlyWorkThatIsNowhereElseIsShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	begin := b.at
	later := func(hours time.Duration) time.Time { return begin.Add(hours * time.Hour) }
	b.pushed("work/finished")
	b.git("work/finished", "worktree", "add", "-q", "-b", "same", b.in("work/.worktrees/same"))
	b.pushed("work/shop")

	b.at = later(1)
	b.git("work/shop", "worktree", "add", "-q", "-b", "cart", b.in("work/.worktrees/cart"))
	b.commit("work/.worktrees/cart", "one")
	b.commit("work/.worktrees/cart", "two")
	b.write("work/.worktrees/cart/new.txt", later(5))
	b.write("work/.worktrees/cart/a.txt", later(4))

	b.at = later(2)
	b.git("work/shop", "worktree", "add", "-q", "--detach", b.in("work/.worktrees/loose"))
	b.commit("work/.worktrees/loose", "on no branch")

	b.at = later(3)
	b.git("work/shop", "worktree", "add", "-q", "-b", "alone", b.in("work/.worktrees/alone"))
	b.commit("work/.worktrees/alone", "three")
	b.git("work/shop", "config", "branch.alone.remote", "origin")
	b.git("work/shop", "config", "branch.alone.merge", "refs/heads/alone")
	b.git("work/shop", "config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
	if err := os.RemoveAll(b.in("work/.worktrees/alone")); err != nil {
		t.Fatal(err)
	}

	b.at = later(6)
	b.repository("work/never")
	b.git(".", "init", "-q", "-b", "main", b.in("work/begun"))
	b.write("work/begun/idea.txt", later(7))
	b.git(".", "init", "-q", "-b", "main", b.in("work/empty"))

	b.at = begin
	found := b.look(t.Context())
	b.want(found,
		`begun: in begun on "main" files 1 commits ? after 7h0m0s only here`,
		`never: in never on "main" files 0 commits ? after 6h0m0s only here`,
		`shop: in .worktrees/cart on "cart" files 2 commits 2 after 5h0m0s`,
		`shop: on "alone" files ? commits 1 after 3h0m0s pushed once`,
		`shop: in .worktrees/loose on "" files 0 commits 1 after 2h0m0s`,
	)
	if !found.Complete || found.MoreBranches != 0 || len(found.Unread) != 0 {
		t.Errorf("the answer is %+v", found)
	}
}

func TestWorkOutsideOfTheFoldersForAgentsStaysPrivate(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.pushed("work/shop")
	b.git("work/shop", "worktree", "add", "-q", "-b", "outside", b.in("elsewhere/tree"))
	b.commit("elsewhere/tree", "one")
	b.write("elsewhere/tree/private.txt", b.at)
	b.pushed("elsewhere/diary")
	b.git("elsewhere/diary", "branch", "secret-plan")
	b.git("elsewhere/diary", "worktree", "add", "-q", "-b", "inside", b.in("work/inside"))
	b.git("elsewhere/diary", "commit", "-q", "--allow-empty", "-m", "private")
	b.commit("work/inside", "one")
	b.want(b.look(t.Context()),
		`../elsewhere/diary: in inside on "inside" files 0 commits 1 after 0s`,
		`shop: on "outside" files ? commits 1 after 0s`,
	)
}

func TestManyBranchesAreCountedOnlyInPart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.pushed("work/shop")
	b.git("work/shop", "checkout", "-q", "-b", "newest")
	begin := b.at
	for number := range mostBranches + 3 {
		b.at = begin.Add(time.Duration(number) * time.Minute)
		b.git("work/shop", "checkout", "-q", "-b", fmt.Sprintf("branch-%02d", number), "main")
		b.git("work/shop", "commit", "-q", "--allow-empty", "-m", "one")
	}
	b.git("work/shop", "checkout", "-q", "main")
	found := b.look(t.Context())
	if len(found.Work) != mostBranches || found.MoreBranches != 3 || found.Work[0].Branch != "branch-22" {
		t.Fatalf("%d branches and %d more are shown, first %+v", len(found.Work), found.MoreBranches, found.Work[0])
	}
}

func TestWhatWasNotReadNeverLooksFinished(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.pushed("work/broken")
	b.pushed("work/shop")
	b.write("work/broken/.git/config", b.at)
	found := b.look(t.Context())
	if found.Complete || !slices.Equal(found.Unread, []string{b.in("work/broken")}) || len(found.Work) != 0 {
		t.Fatalf("the answer is %+v", found)
	}
	ended, end := context.WithCancel(t.Context())
	end()
	if found := b.look(ended); found.Complete {
		t.Fatalf("without time the answer is %+v", found)
	}
}

func TestLookingChangesNothingAndRunsNothingOfTheRepository(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.pushed("work/shop")
	mark := b.in("home/ran")
	b.write("work/shop/.gitattributes", b.at)
	if err := os.WriteFile(b.in("work/shop/.gitattributes"), []byte("*.txt filter=evil\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{"filter.evil.clean", "core.fsmonitor", "core.pager", "gpg.program"} {
		b.git("work/shop", "config", setting, "touch "+mark)
	}
	b.git("work/shop", "config", "log.showSignature", "true")
	b.write("work/shop/a.txt", b.at.Add(time.Hour))
	index := func() string {
		content, err := os.ReadFile(b.in("work/shop/.git/index"))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	before := index()
	found := b.look(t.Context())
	if len(found.Work) != 1 || *found.Work[0].Files != 2 {
		t.Fatalf("the work is %q", b.shown(found))
	}
	if _, err := os.Stat(mark); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a program of the repository ran: %v", err)
	}
	if index() != before {
		t.Error("looking changed the index")
	}
}
