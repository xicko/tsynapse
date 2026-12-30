//go:build darwin || linux

package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestARepositoryIsClonedWithTheLoginOfGit(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	there := b.remote()
	above := t.TempDir()
	if err := os.Mkdir(filepath.Join(above, "shop"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := b.program.Clone(t.Context(), above, "shop", []string{there.address}); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("without a login the clone says %v", err)
	}
	b.signIn()
	if err := b.program.Clone(t.Context(), above, "shop", []string{there.address + "/nothing", there.address}); err != nil {
		t.Fatal(explained(err))
	}
	made := filepath.Join(above, "shop")
	if head, want := strings.TrimSpace(b.git(made, "rev-parse", "HEAD")), there.read("rev-parse", "main"); head != want {
		t.Fatalf("the clone is at %s, want %s", head, want)
	}
	if kept := b.git(made, "config", "--local", "--list"); strings.Contains(kept, "a-password") || strings.Contains(kept, "hookspath") {
		t.Fatalf("the clone keeps %s", kept)
	}
}

func TestOnlyAnAddressIsCloned(t *testing.T) {
	t.Parallel()
	sources, err := SourcesOf("github.com/acme/shop")
	if err != nil || sources[0] != "https://github.com/acme/shop.git" || sources[1] != "ssh://git@github.com/acme/shop.git" {
		t.Fatalf("the sources are %q, %v", sources, err)
	}
	for _, address := range []string{"", "github.com", "/etc/passwd", "ann:secret@github.com/a/b", "github.com/a/b?x=1", "-oProxyCommand=x/a", "ext::sh/a", "github.com/a b/c", "github.com/a%0ab"} {
		if sources, err := SourcesOf(address); err == nil {
			t.Errorf("%q gives %q", address, sources)
		}
	}
}
