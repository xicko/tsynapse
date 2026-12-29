package explorer

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	kindFolder = "folder"
	kindFile   = "file"
	kindLink   = "link"
	kindOther  = "other"
	toNothing  = "nothing"

	readAtOnce  = 1000
	hubSettings = "hub.env"

	neverOnWindows = `\:*?"<>|`
	anyWrite       = 0o222
)

func (c computer) locate(ctx context.Context, spot nodelink.ExplorerSpot) (place, string, error) {
	inside, isPath := nodelink.ExplorerPathOnDisk(spot.Path)
	if !isPath || !isPossibleOn(runtime.GOOS, inside) {
		return place{}, "", errBadName
	}
	at, err := c.find(ctx, spot.PlaceID)
	if err != nil {
		return place{}, "", err
	}
	return at, filepath.Join(at.root, filepath.FromSlash(inside)), nil
}

func isPossibleOn(system, path string) bool {
	return system != "windows" || !strings.ContainsAny(path, neverOnWindows)
}

func (c computer) follow(at place, full string) (string, error) {
	guarded := c.guarded()
	if repositories.IsProtected(guarded, full) {
		return "", errGuarded
	}
	real, err := filepath.EvalSymlinks(full)
	if errors.Is(err, fs.ErrNotExist) && !isFolder(at.root) {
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

func (c computer) refuseOwn(real string) error {
	own, err := os.Stat(c.own)
	isThere := err == nil
	for at := real; ; at = filepath.Dir(at) {
		if entry, err := os.Lstat(at); err == nil && isThere && os.SameFile(entry, own) {
			return errOwnFolder
		}
		if _, err := os.Lstat(filepath.Join(at, hubSettings)); err == nil {
			return errOwnFolder
		}
		if at == filepath.Dir(at) {
			return nil
		}
	}
}

func (c computer) read(folder string) ([]nodelink.ExplorerEntry, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	opened, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = opened.Close() }()
	own, _ := os.Stat(c.own)
	entries := []nodelink.ExplorerEntry{}
	for {
		found, err := opened.ReadDir(readAtOnce)
		for _, one := range found {
			details, err := one.Info()
			if err != nil || own != nil && os.SameFile(details, own) {
				continue
			}
			entries = append(entries, c.entry(folder, details))
		}
		switch {
		case len(entries) > mostInFolder:
			return nil, errTooMany
		case errors.Is(err, io.EOF):
			return entries, nil
		case err != nil:
			return nil, err
		}
	}
}

func (c computer) entry(folder string, details fs.FileInfo) nodelink.ExplorerEntry {
	changed := details.ModTime().UTC()
	entry := nodelink.ExplorerEntry{
		Name:       nodelink.ShownExplorerName(details.Name()),
		Kind:       kindOf(details.Mode()),
		ChangedAt:  &changed,
		IsHidden:   strings.HasPrefix(details.Name(), ".") || isMarkedHidden(details),
		IsReadOnly: details.Mode().Type()&fs.ModeSymlink == 0 && details.Mode().Perm()&anyWrite == 0,
	}
	if entry.Kind == kindLink {
		entry.LeadsTo = c.leadsTo(filepath.Join(folder, details.Name()))
	}
	if entry.Kind == kindFile {
		size := details.Size()
		entry.SizeBytes = &size
		entry.HasThumbnail = isDrawable(details.Name(), size)
	}
	return entry
}

func (c computer) leadsTo(link string) string {
	target, err := os.Stat(link)
	switch {
	case err != nil:
		return toNothing
	case target.IsDir():
		return kindFolder
	case target.Mode().IsRegular():
		return kindFile
	default:
		return toNothing
	}
}

func kindOf(mode fs.FileMode) string {
	switch {
	case mode.IsDir():
		return kindFolder
	case mode.IsRegular():
		return kindFile
	case mode&fs.ModeSymlink != 0:
		return kindLink
	default:
		return kindOther
	}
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
	if !isFolder(real) {
		return nil, errNoFolder
	}
	entries, err := c.read(real)
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(asked.Search))
	chosen := entries[:0]
	for _, entry := range entries {
		if isShown(entry, asked.Hidden, words) {
			chosen = append(chosen, entry)
		}
	}
	return &list{spot: asked.ExplorerSpot, entries: sorted(chosen, asked.Sort, asked.Descending), canWrite: mayWrite(real), mark: markOf(chosen)}, nil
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
	told := nodelink.ExplorerDetails{ExplorerEntry: c.entry(filepath.Dir(real), details), Folder: nodelink.ShownExplorerName(filepath.Dir(full))}
	if told.Kind == kindLink {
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
