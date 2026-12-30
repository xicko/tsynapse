package explorer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/node/private"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	kindFolder = "folder"
	kindFile   = "file"
	kindLink   = "link"
	kindOther  = "other"
	toNothing  = "nothing"
)

func (c computer) locate(ctx context.Context, spot nodelink.ExplorerSpot) (place, string, error) {
	inside, isPath := nodelink.ExplorerPathOnDisk(spot.Path)
	if !isPath || !isPossibleHere(inside) {
		return place{}, "", errBadName
	}
	at, err := c.find(ctx, spot.PlaceID)
	if err != nil {
		return place{}, "", err
	}
	return at, filepath.Join(at.root, filepath.FromSlash(inside)), nil
}

func isPossibleHere(path string) bool {
	return runtime.GOOS != "windows" || isPossibleOnWindows(path)
}

func isPossibleOnWindows(path string) bool {
	if path == "" {
		return true
	}
	for part := range strings.SplitSeq(path, "/") {
		if !filename.SuitsWindows(part) {
			return false
		}
	}
	return true
}

func (c computer) follow(at place, full string) (string, error) {
	guarded := c.guarded()
	if repositories.IsProtected(guarded, full) {
		return "", errGuarded
	}
	real, err := filepath.EvalSymlinks(full)
	if errors.Is(err, fs.ErrNotExist) && !c.isFolder(at.root) {
		return "", errGone
	}
	if err != nil {
		return "", err
	}
	if repositories.IsProtected(guarded, real) {
		return "", errGuarded
	}
	return real, c.refuseOwn(real)
}

func (c computer) reach(at place, full string) (string, error) {
	if full == filepath.Clean(at.root) {
		return c.follow(at, full)
	}
	folder, err := c.follow(at, filepath.Dir(full))
	if err != nil {
		return "", err
	}
	real := filepath.Join(folder, filepath.Base(full))
	if repositories.IsProtected(c.guarded(), real) {
		return "", errGuarded
	}
	return real, c.refuseOwn(real)
}

func (c computer) list(ctx context.Context, asked nodelink.ExplorerList) (*list, error) {
	at, full, err := c.locate(ctx, asked.ExplorerSpot)
	if err != nil {
		return nil, err
	}
	real, err := c.follow(at, full)
	if err != nil {
		return nil, err
	}
	if !c.isFolder(real) {
		return nil, errNoFolder
	}
	entries, err := c.read(ctx, real)
	if err != nil {
		return nil, err
	}
	return listOf(asked, entries, mayWrite(real)), nil
}

func listOf(asked nodelink.ExplorerList, entries []nodelink.ExplorerEntry, canWrite bool) *list {
	words := strings.Fields(strings.ToLower(asked.Search))
	chosen := entries[:0]
	for _, entry := range entries {
		if isShown(entry, asked.Hidden, words) {
			chosen = append(chosen, entry)
		}
	}
	return &list{spot: asked.ExplorerSpot, entries: sorted(chosen, asked.Sort, asked.Descending), canWrite: canWrite, mark: markOf(chosen)}
}

func (c computer) look(ctx context.Context, spot nodelink.ExplorerSpot) (nodelink.ExplorerDetails, error) {
	at, full, err := c.locate(ctx, spot)
	if err != nil {
		return nodelink.ExplorerDetails{}, err
	}
	real, err := c.reach(at, full)
	if err != nil {
		return nodelink.ExplorerDetails{}, err
	}
	details, err := os.Lstat(real)
	if err != nil {
		return nodelink.ExplorerDetails{}, err
	}
	told := nodelink.ExplorerDetails{ExplorerEntry: c.glance(ctx).entry(filepath.Dir(real), details), Folder: nodelink.ShownExplorerName(filepath.Dir(full)), IsPrivate: private.IsPrivate(real)}
	if told.Kind == kindLink {
		if end, err := c.follow(at, full); err == nil {
			told.IsPrivate = private.IsPrivate(end)
		}
		if target, err := os.Readlink(real); err == nil {
			told.Target = nodelink.ShownExplorerName(target)
		}
	}
	if made := madeAt(real, details); !made.IsZero() {
		made = made.UTC()
		told.CreatedAt = &made
	}
	return told, nil
}
