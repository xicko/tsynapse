//go:build darwin || linux

package checkouts

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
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
	return &bench{t: t, base: base, path: path, program: git.New(path, []string{"HOME=" + base, "PATH=" + os.Getenv("PATH")})}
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

func (b *bench) repository(name string) {
	b.t.Helper()
	b.git("init", "-q", "-b", "main", b.at(name))
	b.git("-C", b.at(name), "commit", "-q", "--allow-empty", "-m", "first")
}

func (b *bench) worktree(repository, name string) {
	b.t.Helper()
	b.git("-C", b.at(repository), "worktree", "add", "-q", "-b", filepath.Base(name), b.at(name))
}

func (b *bench) want(found Found, wanted map[string][]string) {
	b.t.Helper()
	if len(found.Repositories) != len(wanted) {
		b.t.Errorf("%d repositories were found, not %d", len(found.Repositories), len(wanted))
	}
	for _, repository := range found.Repositories {
		var names []string
		for _, checkout := range repository.Checkouts {
			name, _ := filepath.Rel(b.base, checkout.Path)
			names = append(names, name)
		}
		slices.Sort(names)
		if name, _ := filepath.Rel(b.base, repository.Path); !slices.Equal(names, wanted[name]) {
			b.t.Errorf("%s has the checkouts %q, not %q", name, names, wanted[name])
		}
	}
}

func TestEveryRepositoryIsFoundOnceWithAllItsCheckouts(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository("work/shop")
	b.worktree("work/shop", "work/.worktrees/hidden")
	b.worktree("work/shop", "work/beside")
	b.worktree("work/shop", "outside")
	b.repository("private/notes")
	b.repository("private/unnamed")
	inside := b.at("private/notes/in/a/folder")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(b.at("work"), b.at("link")); err != nil {
		t.Fatal(err)
	}
	found := Find(t.Context(), b.program, []string{b.at("work"), b.at("link")}, []string{inside, b.at("outside"), b.at("no/repository")})
	if !found.Complete {
		t.Error("the answer is not complete")
	}
	b.want(found, map[string][]string{
		"work/shop":     {"outside", "work/.worktrees/hidden", "work/beside", "work/shop"},
		"private/notes": {"private/notes"},
	})
}

func TestARepositoryIsAsNewAsItsNewestCheckout(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository("work/quiet")
	b.repository("work/busy")
	b.worktree("work/busy", "work/.worktrees/tree")
	now := time.Now().Truncate(time.Second)
	b.touch(now.Add(-48*time.Hour), "work/busy/.git", "work/busy/.git/HEAD", "work/busy/.git/index", "work/.worktrees/tree/.git", "work/busy/.git/worktrees/tree/HEAD")
	b.touch(now.Add(-24*time.Hour), "work/quiet/.git", "work/quiet/.git/HEAD", "work/quiet/.git/index")
	b.touch(now, "work/busy/.git/worktrees/tree/index")
	found := Find(t.Context(), b.program, []string{b.at("work")}, nil).Repositories
	if len(found) != 2 || found[0].Path != b.at("work/busy") || !found[0].ChangedAt.Equal(now) {
		t.Fatalf("the repositories are %+v", found)
	}
}

func (b *bench) touch(at time.Time, names ...string) {
	b.t.Helper()
	for _, name := range names {
		if err := os.Chtimes(b.at(name), at, at); err != nil {
			b.t.Fatal(err)
		}
	}
}

func TestARepositoryThatCannotBeReadIsNamed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository("work/shop")
	b.repository("work/broken")
	if err := os.WriteFile(b.at("work/broken/.git/config"), []byte("[core\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	found := Find(t.Context(), b.program, []string{b.at("work")}, nil)
	if found.Complete || len(found.Repositories) != 2 {
		t.Fatalf("the answer is %+v", found)
	}
	for _, repository := range found.Repositories {
		if isBroken := repository.Path == b.at("work/broken"); repository.Unread != isBroken || len(repository.Checkouts) == 0 != isBroken {
			t.Errorf("the repository is %+v", repository)
		}
	}
	ended, end := context.WithCancel(t.Context())
	end()
	if found := Find(ended, b.program, nil, []string{b.at("work/shop")}); found.Complete || len(found.Repositories) != 1 || !found.Repositories[0].Unread {
		t.Errorf("without time the answer is %+v", found)
	}
}

func TestTheCheckoutOfABareRepositoryIsFound(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository("work/shop")
	b.git("clone", "-q", "--bare", b.at("work/shop"), b.at("elsewhere/shop.git"))
	b.worktree("elsewhere/shop.git", "trees/fix")
	found := Find(t.Context(), b.program, []string{b.at("trees")}, nil)
	b.want(found, map[string][]string{"elsewhere/shop.git": {"trees/fix"}})
}
