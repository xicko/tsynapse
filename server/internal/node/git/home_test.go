//go:build darwin || linux

package git

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOneRepositoryHasOneAddress(t *testing.T) {
	t.Parallel()
	for remote, want := range map[string]string{
		"https://example.com/me/shop.git":           "example.com/me/shop",
		"https://me:secret@Example.com/me/shop":     "example.com/me/shop",
		"https://example.com/me/shop/?token=secret": "example.com/me/shop",
		"git@example.com:me/shop.git":               "example.com/me/shop",
		"example.com:me/shop.git/":                  "example.com/me/shop",
		"ssh://git@example.com:2222/me/shop.git":    "example.com/me/shop",
		"git+ssh://git@example.com/Me/Shop":         "example.com/Me/Shop",
		"/srv/git/shop.git":                         "",
		"../shop":                                   "",
		"file:///srv/git/shop.git":                  "",
		`C:\work\shop`:                              "",
		"C:/work/shop":                              "",
		"ext::sh -c secret":                         "",
		"https://example.com":                       "",
		"git@example.com:me/shop with secret":       "",
		"":                                          "",
	} {
		if got := addressOf(remote); got != want {
			t.Errorf("%q has the address %q, want %q", remote, got, want)
		}
	}
}

func (b *bench) homeOf(folder string) Home {
	b.t.Helper()
	home, err := b.program.Home(b.t.Context(), folder)
	if err != nil {
		b.t.Fatal(err)
	}
	return home
}

func TestAWorktreeBelongsToItsRepository(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"app/a.txt": "one\n"})
	beside := filepath.Join(filepath.Dir(b.folder), "beside")
	b.git(b.folder, "worktree", "add", "-q", beside)
	for top, isApart := range map[string]bool{b.folder: false, beside: true} {
		for _, folder := range []string{top, filepath.Join(top, "app")} {
			if home := b.homeOf(folder); home != (Home{Top: top, Main: b.folder, IsApart: isApart}) {
				t.Errorf("%s belongs to %+v", folder, home)
			}
		}
	}
	b.git(b.folder, "remote", "add", "backup", "https://token@example.com/me/copy.git")
	if home := b.homeOf(beside); home.Remote != "example.com/me/copy" {
		t.Errorf("with one remote it belongs to %+v", home)
	}
	b.git(b.folder, "config", "url.git@example.com:.insteadOf", "mine:")
	b.git(b.folder, "remote", "add", "origin", "mine:me/shop")
	if home := b.homeOf(b.folder); home != (Home{Top: b.folder, Main: b.folder, Remote: "example.com/me/shop"}) {
		t.Errorf("with its origin it belongs to %+v", home)
	}
}

func TestAWorktreeOfABareRepositoryBelongsToIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(nil)
	base := filepath.Dir(b.folder)
	bare, tree := filepath.Join(base, "shop.git"), filepath.Join(base, "tree")
	b.git(base, "clone", "-q", "--bare", b.folder, bare)
	b.git(bare, "worktree", "add", "-q", tree, "main")
	if home := b.homeOf(tree); home != (Home{Top: tree, Main: bare, IsApart: true}) {
		t.Errorf("it belongs to %+v", home)
	}
}

func TestAFolderWithoutGitHasNoRepository(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if err := os.MkdirAll(b.folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if home, err := b.program.Home(t.Context(), b.folder); !errors.Is(err, ErrNoRepository) {
		t.Fatalf("it belongs to %+v, %v", home, err)
	}
}
