package repositories

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	marker     = ".git"
	readAtOnce = 500
)

type Limits struct {
	Depth   int
	Entries int
	Results int
}

type Repository struct {
	Path      string
	ChangedAt time.Time
}

type Found struct {
	Repositories []Repository
	Complete     bool
}

var (
	uninteresting = []string{"node_modules", "vendor", "Library"}
	guardedAtHome = []string{"Desktop", "Documents", "Downloads", "Movies", "Music", "Pictures", "Public", "Library"}
)

func Usual() Limits {
	return Limits{Depth: 4, Entries: 20_000, Results: 500}
}

type place struct {
	path  string
	depth int
}

func Find(ctx context.Context, roots []string, limits Limits) Found {
	guarded := guardedFolders()
	found := Found{Complete: true}
	seen := map[string]bool{}
	queue := make([]place, 0, len(roots))
	for _, root := range roots {
		queue = append(queue, place{path: filepath.Clean(root)})
	}
	entries := 0
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		if seen[next.path] {
			continue
		}
		seen[next.path] = true
		if ctx.Err() != nil || entries >= limits.Entries || len(found.Repositories) >= limits.Results {
			found.Complete = false
			break
		}
		if changedAt, isRepository := LastChange(next.path); isRepository {
			found.Repositories = append(found.Repositories, Repository{Path: next.path, ChangedAt: changedAt})
			if next.depth > 0 {
				continue
			}
		}
		if next.depth >= limits.Depth {
			continue
		}
		folders, read := subfolders(ctx, next.path, limits.Entries-entries)
		entries += read
		for _, name := range folders {
			path := filepath.Join(next.path, name)
			if !slices.Contains(guarded, path) {
				queue = append(queue, place{path: path, depth: next.depth + 1})
			}
		}
	}
	slices.SortStableFunc(found.Repositories, func(left, right Repository) int { return right.ChangedAt.Compare(left.ChangedAt) })
	return found
}

func IsProtected(guarded []string, path string) bool {
	return slices.ContainsFunc(guarded, func(folder string) bool {
		inside := strings.ToLower(filepath.Clean(path)) + string(filepath.Separator)
		return strings.HasPrefix(inside, strings.ToLower(folder)+string(filepath.Separator))
	})
}

func Protected() []string {
	if MayReadAll() {
		return nil
	}
	return guardedFolders()
}

func guardedFolders() []string {
	home, err := os.UserHomeDir()
	if err != nil || runtime.GOOS != "darwin" {
		return nil
	}
	guarded := make([]string, 0, len(guardedAtHome))
	for _, name := range guardedAtHome {
		guarded = append(guarded, filepath.Join(home, name))
	}
	return guarded
}

func MayReadAll() bool {
	home, err := os.UserHomeDir()
	if err != nil || runtime.GOOS != "darwin" {
		return err == nil
	}
	onlyWithFullAccess, err := os.OpenInRoot(filepath.Join(home, "Library", "Application Support", "com.apple.TCC"), "TCC.db")
	return err == nil && onlyWithFullAccess.Close() == nil
}

func LastChange(folder string) (time.Time, bool) {
	inside := filepath.Join(folder, marker)
	details, err := os.Lstat(inside)
	if err != nil {
		return time.Time{}, false
	}
	latest := details.ModTime()
	if private, isNamed := privateFolder(folder); isNamed && !details.IsDir() {
		inside = private
	}
	for _, name := range []string{"HEAD", "index"} {
		if changed, err := os.Lstat(filepath.Join(inside, name)); err == nil && changed.ModTime().After(latest) {
			latest = changed.ModTime()
		}
	}
	return latest, true
}

func subfolders(ctx context.Context, folder string, most int) (names []string, read int) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, 0
	}
	defer func() { _ = root.Close() }()
	opened, err := root.Open(".")
	if err != nil {
		return nil, 0
	}
	defer func() { _ = opened.Close() }()
	for read < most && ctx.Err() == nil {
		entries, err := opened.ReadDir(min(readAtOnce, most-read))
		read += len(entries)
		for _, entry := range entries {
			if isWorthALook(entry) {
				names = append(names, entry.Name())
			}
		}
		if err != nil || len(entries) == 0 {
			break
		}
	}
	slices.Sort(names)
	return names, read
}

func isWorthALook(entry fs.DirEntry) bool {
	return entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") && !slices.Contains(uninteresting, entry.Name())
}
