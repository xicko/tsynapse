package leftovers

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	builtLately = 10 * time.Minute
	worthAsking = 1 << 20
	asideName   = ".tsyn-cleared-"
	ignoresAll  = "*\n"
)

var (
	ErrBuildsChanged = errors.New("the builds of this worktree are not as they were")
	ErrBuiltLately   = errors.New("something was built there a moment ago")
)

type InUseError struct{ Program string }

func (e *InUseError) Error() string { return e.Program + " runs in this worktree" }

type Build struct {
	Folder string
	Bytes  int64
}

func (w *Worktree) BuildsToClear(weight Weight) []Build {
	if !MayRemove() || w.Locked || w.Unread {
		return nil
	}
	var builds []Build
	for _, folder := range w.Builds {
		if weighed, isWeighed := weight.Builds[folder]; isWeighed && !weighed.Holds && weighed.Bytes >= worthAsking {
			builds = append(builds, Build{Folder: folder, Bytes: weighed.Bytes})
		}
	}
	slices.SortFunc(builds, func(one, other Build) int {
		return cmp.Or(cmp.Compare(other.Bytes, one.Bytes), cmp.Compare(one.Folder, other.Folder))
	})
	return builds
}

func ClearBuilds(ctx context.Context, program git.Program, worktree Worktree, wanted []string, now time.Time) (bytes int64, err error) {
	if err := worktree.look(ctx, program); err != nil {
		return 0, err
	}
	weight, err := weigh(ctx, Load{Folder: worktree.Path, Builds: worktree.Builds})
	if err != nil {
		return 0, err
	}
	known := worktree.BuildsToClear(weight)
	for _, folder := range wanted {
		at := slices.IndexFunc(known, func(build Build) bool { return build.Folder == folder })
		if at < 0 {
			return 0, ErrBuildsChanged
		}
		if now.Sub(weight.Builds[folder].ChangedAt) < builtLately {
			return 0, ErrBuiltLately
		}
		bytes += known[at].Bytes
	}
	user, err := processes.Inside(ctx, worktree.Path)
	if err != nil {
		return 0, err
	}
	if user != "" {
		return 0, &InUseError{Program: user}
	}
	return bytes, deleteFolders(ctx, worktree.Path, wanted, weight.Builds)
}

type setAside struct{ folder, place string }

func (s setAside) build() string { return path.Join(s.place, path.Base(s.folder)) }

func deleteFolders(ctx context.Context, top string, folders []string, seen map[string]Weight) (err error) {
	root, err := os.OpenRoot(top)
	if err != nil {
		return fmt.Errorf("open a worktree: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	var aside []setAside
	for _, folder := range folders {
		place, err := moveAside(root, folder)
		if err != nil {
			return errors.Join(err, bringBack(root, aside))
		}
		aside = append(aside, setAside{folder: folder, place: place})
	}
	for _, one := range aside {
		if err := one.isAs(ctx, top, seen[one.folder]); err != nil {
			return errors.Join(err, bringBack(root, aside))
		}
	}
	for _, one := range aside {
		if failed := root.RemoveAll(one.place); failed != nil {
			err = errors.Join(err, fmt.Errorf("delete a build: %w", failed))
		}
	}
	return err
}

func (s setAside) isAs(ctx context.Context, top string, seen Weight) error {
	now, err := weigh(ctx, Load{Folder: filepath.Join(top, filepath.FromSlash(s.build()))})
	if err != nil {
		return err
	}
	if now.Holds || !now.ChangedAt.Equal(seen.ChangedAt) {
		return ErrBuildsChanged
	}
	return nil
}

func bringBack(root *os.Root, aside []setAside) (err error) {
	for _, one := range aside {
		failed := root.Rename(one.build(), one.folder)
		if failed == nil {
			failed = root.RemoveAll(one.place)
		}
		if failed != nil {
			err = errors.Join(err, fmt.Errorf("bring a build back: %w", failed))
		}
	}
	return err
}

func moveAside(root *os.Root, folder string) (place string, err error) {
	details, err := root.Lstat(folder)
	if err != nil {
		return "", fmt.Errorf("find a build: %w", err)
	}
	if !details.IsDir() {
		return "", fs.ErrInvalid
	}
	place = path.Join(path.Dir(folder), asideName+rand.Text())
	if err := root.Mkdir(place, 0o700); err != nil {
		return "", fmt.Errorf("make a folder for a build: %w", err)
	}
	if err := moveInto(root, folder, place); err != nil {
		return "", errors.Join(err, root.RemoveAll(place))
	}
	return place, nil
}

func moveInto(root *os.Root, folder, place string) error {
	for name, content := range map[string]string{".gitignore": ignoresAll, git.CacheTag: git.CacheSignature + "\n"} {
		if err := root.WriteFile(path.Join(place, name), []byte(content), 0o600); err != nil {
			return fmt.Errorf("mark a folder for a build: %w", err)
		}
	}
	if err := root.Rename(folder, path.Join(place, path.Base(folder))); err != nil {
		return fmt.Errorf("move a build aside: %w", err)
	}
	return nil
}
