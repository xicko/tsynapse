//go:build darwin || linux

package repositories

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func folder(t *testing.T, parts ...string) string {
	t.Helper()
	path := filepath.Join(parts...)
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func repository(t *testing.T, changed time.Time, parts ...string) string {
	t.Helper()
	path := folder(t, parts...)
	head := filepath.Join(folder(t, path, marker), "HEAD")
	if err := os.WriteFile(head, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{head, filepath.Dir(head)} {
		if err := os.Chtimes(name, changed, changed); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func paths(found Found) []string {
	var paths []string
	for _, repository := range found.Repositories {
		paths = append(paths, repository.Path)
	}
	return paths
}

func TestRepositoriesAreFoundNewestFirst(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	day := time.Now().Add(-24 * time.Hour).Truncate(time.Second)
	old := repository(t, day, root, "old")
	recent := repository(t, day.Add(3*time.Hour), root, "work", "client", "recent")
	middle := repository(t, day.Add(time.Hour), root, "work", "middle")
	for _, hidden := range [][]string{
		{root, "old", "submodule"}, {root, ".cache", "tool"}, {root, "node_modules", "package"}, {root, "vendor", "library"},
		{root, "a", "b", "c", "d", "too-deep"}, {outside, "elsewhere"},
	} {
		repository(t, day.Add(5*time.Hour), hidden...)
	}
	if err := os.Symlink(filepath.Join(outside, "elsewhere"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	found := Find(t.Context(), []string{root, filepath.Join(root, "work"), filepath.Join(root, "missing")}, Usual())
	if !found.Complete || !slices.Equal(paths(found), []string{recent, middle, old}) {
		t.Fatalf("found %+v", found)
	}
	if !found.Repositories[2].ChangedAt.Equal(day) {
		t.Fatalf("the oldest changed at %s, want %s", found.Repositories[2].ChangedAt, day)
	}
}

func TestARootThatIsARepositoryIsSearchedToo(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	now := time.Now().Truncate(time.Second)
	repository(t, now, root)
	inside := repository(t, now.Add(-time.Hour), root, "inside")
	if found := Find(t.Context(), []string{root}, Usual()); !slices.Equal(paths(found), []string{root, inside}) {
		t.Fatalf("found %+v", found)
	}
}

func TestAHugeFolderEndsTheSearch(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for number := range 60 {
		repository(t, time.Now(), root, fmt.Sprintf("project-%02d", number))
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	for name, test := range map[string]struct {
		ctx    context.Context
		limits Limits
		most   int
	}{
		"entries": {t.Context(), Limits{Depth: 4, Entries: 20, Results: 500}, 20},
		"results": {t.Context(), Limits{Depth: 4, Entries: 20_000, Results: 7}, 7},
		"time":    {ended, Usual(), 0},
	} {
		if found := Find(test.ctx, []string{root}, test.limits); found.Complete || len(found.Repositories) > test.most {
			t.Errorf("%s: found %d, complete %t", name, len(found.Repositories), found.Complete)
		}
	}
}
