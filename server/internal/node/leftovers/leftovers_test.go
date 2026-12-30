//go:build darwin || linux

package leftovers

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/checkouts"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/until"
)

type bench struct {
	t       *testing.T
	base    string
	path    string
	program git.Program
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
	b := &bench{t: t, base: base, path: path, program: git.New(path, []string{"HOME=" + base, "PATH=" + os.Getenv("PATH")})}
	b.git("init", "-q", "--bare", "-b", "main", b.at("remote"))
	b.git("init", "-q", "-b", "main", b.at("work/shop"))
	b.write("work/shop/.gitignore", "node_modules/\n.env\n")
	b.git("-C", b.at("work/shop"), "add", "-A")
	b.git("-C", b.at("work/shop"), "commit", "-q", "-m", "first")
	b.git("-C", b.at("work/shop"), "remote", "add", "origin", b.at("remote"))
	b.git("-C", b.at("work/shop"), "push", "-q", "-u", "origin", "main")
	return b
}

func (b *bench) at(name string) string { return filepath.Join(b.base, filepath.FromSlash(name)) }

func (b *bench) git(arguments ...string) {
	b.t.Helper()
	command := exec.CommandContext(b.t.Context(), b.path, append([]string{"-c", "user.name=Someone", "-c", "user.email=someone@example.com"}, arguments...)...)
	command.Dir, command.Env = b.base, []string{"HOME=" + b.base, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1"}
	if output, err := command.CombinedOutput(); err != nil {
		b.t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
}

func (b *bench) write(name, content string) {
	b.t.Helper()
	if err := os.MkdirAll(filepath.Dir(b.at(name)), 0o700); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(b.at(name), []byte(content), 0o600); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) worktree(name string) string {
	b.t.Helper()
	b.git("-C", b.at("work/shop"), "worktree", "add", "-q", "-b", filepath.Base(name), b.at(name))
	return b.at(name)
}

func (b *bench) found() checkouts.Found {
	return checkouts.Find(b.t.Context(), b.program, []string{b.at("work")}, nil)
}

func (b *bench) commitIn(folder string) {
	b.t.Helper()
	b.git("-C", folder, "commit", "-q", "--allow-empty", "-m", "more")
}

func (b *bench) branches() []string {
	b.t.Helper()
	output, err := exec.CommandContext(b.t.Context(), b.path, "-C", b.at("work/shop"), "for-each-ref", "--format=%(refname:short)", "refs/heads").Output()
	if err != nil {
		b.t.Fatal(err)
	}
	return strings.Fields(string(output))
}

func (b *bench) remove(name string) {
	b.t.Helper()
	if err := os.RemoveAll(b.at(name)); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) protect(name string) {
	b.t.Helper()
	if err := os.Chmod(b.at(name), 0o500); err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(func() { _ = os.Chmod(b.at(name), 0o700) })
}

func (b *bench) stopInRebase(folder string) {
	b.t.Helper()
	b.write("work/shop/.gitignore", "node_modules/\n.env\n*.main\n")
	b.git("-C", b.at("work/shop"), "commit", "-q", "-a", "-m", "on main")
	b.git("-C", b.at("work/shop"), "push", "-q", "origin", "main")
	b.write(filepath.Join("work", filepath.Base(folder), ".gitignore"), "node_modules/\n.env\n*.tree\n")
	b.git("-C", folder, "commit", "-q", "-a", "-m", "on the tree")
	b.tryGit("-C", folder, "-c", "user.name=Someone", "-c", "user.email=someone@example.com", "rebase", "-q", "origin/main")
	b.git("-C", folder, "checkout", "-q", "HEAD", "--", ".gitignore")
}

func (b *bench) look() map[string]Worktree {
	b.t.Helper()
	seen := map[string]Worktree{}
	for _, worktree := range Look(b.t.Context(), b.program, b.found(), b.isAllowed) {
		seen[filepath.Base(worktree.Path)] = worktree
	}
	return seen
}

func TestEachWorktreeSaysWhatWouldBeLost(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/.worktrees/done")
	b.write("work/.worktrees/done/node_modules/a.js", "made again")
	b.worktree("work/.worktrees/changed")
	b.write("work/.worktrees/changed/new.txt", "new")
	b.write("work/.worktrees/changed/.gitignore", "node_modules/\n.env\n*.log\n")
	ahead := b.worktree("work/.worktrees/ahead")
	b.git("-C", ahead, "commit", "-q", "--allow-empty", "-m", "second")
	b.git("-C", ahead, "push", "-q", "origin", "ahead")
	b.worktree("work/.worktrees/secret")
	b.write("work/.worktrees/secret/.env", "KEY=1")
	b.git("-C", b.at("work/shop"), "worktree", "lock", b.worktree("work/.worktrees/held"))
	b.git("-C", b.at("work/shop"), "worktree", "add", "-q", "--detach", b.at("work/.worktrees/loose"))
	b.git("-C", b.at("work/.worktrees/loose"), "commit", "-q", "--allow-empty", "-m", "on no branch")
	b.worktree("outside")

	seen := b.look()
	if len(seen) != 6 {
		t.Fatalf("%d worktrees were seen: %+v", len(seen), seen)
	}
	for name, want := range map[string]Worktree{
		"done":    {},
		"changed": {Left: git.Left{Files: 2}},
		"ahead":   {Unmerged: 1},
		"secret":  {Left: git.Left{IgnoredCount: 1, Ignored: []string{".env"}}},
		"held":    {Checkout: git.Checkout{Locked: true}},
		"loose":   {Left: git.Left{Loose: 1}, Unmerged: 1},
	} {
		got := seen[name]
		isRight := got.Files == want.Files && got.Unmerged == want.Unmerged && got.Loose == want.Loose && got.Locked == want.Locked &&
			got.IgnoredCount == want.IgnoredCount && slices.Equal(got.Ignored, want.Ignored)
		if !isRight || !got.HasMain || got.Unread || got.Repository != b.at("work/shop") || got.ChangedAt.IsZero() {
			t.Errorf("%s is %+v", name, got)
		}
	}
	if seen["loose"].Branch != "" || seen["done"].Branch != "done" {
		t.Errorf("the branches are %q and %q", seen["loose"].Branch, seen["done"].Branch)
	}
}

func TestWithoutAMainBranchNothingCountsAsMerged(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/.worktrees/tree")
	b.git("-C", b.at("work/shop"), "remote", "set-url", "origin", b.at("gone"))
	if seen := b.look()["tree"]; !seen.HasMain {
		t.Fatalf("a remote that does not answer hides the main branch that is known: %+v", seen)
	}
	b.git("-C", b.at("work/shop"), "remote", "remove", "origin")
	if seen := b.look()["tree"]; seen.HasMain || seen.Unread {
		t.Fatalf("a repository without a remote is %+v", seen)
	}
}

func TestAWorktreeThatCannotBeReadIsNotEmpty(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	tree := b.worktree("work/.worktrees/tree")
	b.git("init", "-q", b.at("work/other"))
	b.write("work/.worktrees/tree/.git", "gitdir: "+b.at("work/other/.git")+"\n")
	if seen := b.look()["tree"]; !seen.Unread {
		t.Fatalf("%s belongs to another repository now and is %+v", tree, seen)
	}
}

func TestTheWeightIsWhatRemovingSetsFree(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	content := strings.Repeat("a", 64<<10)
	b.write("store/kept", content)
	b.write("tree/own", content)
	b.write("tree/twice", content)
	for from, to := range map[string]string{"store/kept": "tree/shared", "tree/twice": "tree/again"} {
		if err := os.Link(b.at(from), b.at(to)); err != nil {
			t.Fatal(err)
		}
	}
	changedAt := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := os.Chtimes(b.at("tree/own"), changedAt, changedAt); err != nil {
		t.Fatal(err)
	}
	weight, err := weigh(t.Context(), Load{Folder: b.at("tree")})
	if err != nil {
		t.Fatal(err)
	}
	if least := int64(2 * len(content)); weight.Bytes < least || weight.Bytes > least+32<<10 {
		t.Errorf("%d bytes would be free, not about %d", weight.Bytes, least)
	}
	if !weight.ChangedAt.Equal(changedAt) {
		t.Errorf("it changed at %s, not %s", weight.ChangedAt, changedAt)
	}
}

func TestAWeightComesLaterAndIsKept(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("tree/own", "something")
	scales := Scales{}
	defer scales.Close()
	loads := []Load{{Folder: b.at("tree")}}
	if weights, isWeighing := scales.Of(loads); len(weights) != 0 || !isWeighing {
		t.Fatalf("the first answer is %+v, %t", weights, isWeighing)
	}
	until.True(t, "the weight is known", func() bool {
		weights, isWeighing := scales.Of(loads)
		return weights[loads[0].Folder].Bytes > 0 && !isWeighing
	})
	b.write("later/own", "something")
	loads = append(loads, Load{Folder: b.at("later")})
	if weights, isWeighing := scales.Of(loads); len(weights) != 1 || isWeighing {
		t.Fatalf("a worktree that came later makes it %+v, %t", weights, isWeighing)
	}
	until.True(t, "the weight of the later one is known", func() bool {
		weights, _ := scales.Of(loads)
		return weights[loads[1].Folder].Bytes > 0
	})
	if weights, isWeighing := scales.Of(nil); len(weights) != 0 || isWeighing {
		t.Fatalf("a folder that is gone is still %+v, %t", weights, isWeighing)
	}
}
