package explorer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const newFolderMode = 0o777

func newName(asked string) (string, error) {
	return newNameWhere(asked, isPossibleHere)
}

func newNameWhere(asked string, isPossible func(name string) bool) (string, error) {
	name, isName := nodelink.ExplorerPathOnDisk(asked)
	if !isName || name == "" || strings.Contains(name, "/") || !isPossible(name) {
		return "", errBadName
	}
	if isNameOfOurs(name) {
		return "", errOurName
	}
	return name, nil
}

func (c computer) makeFolder(ctx context.Context, asked nodelink.ExplorerNamed) (nodelink.ExplorerEntry, error) {
	name, err := newName(asked.Name)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	at, full, err := c.locate(ctx, asked.ExplorerSpot)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	real, err := c.follow(at, full)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if !c.isFolder(real) {
		return nodelink.ExplorerEntry{}, errNoFolder
	}
	folder, err := os.OpenRoot(real)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	defer func() { _ = folder.Close() }()
	if err := folder.Mkdir(name, newFolderMode); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	return c.told(ctx, folder, name)
}

func (c computer) rename(ctx context.Context, asked nodelink.ExplorerNamed) (nodelink.ExplorerEntry, error) {
	name, err := newName(asked.Name)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if asked.Path == "" {
		return nodelink.ExplorerEntry{}, errBadName
	}
	at, full, err := c.locate(ctx, asked.ExplorerSpot)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	real, err := c.reach(at, full)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if holds(real, c.kept) {
		return nodelink.ExplorerEntry{}, errHoldsOurs
	}
	folder, err := os.OpenRoot(filepath.Dir(real))
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	defer func() { _ = folder.Close() }()
	if err := renameIn(folder, filepath.Base(real), name); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	return c.told(ctx, folder, name)
}

func (c computer) told(ctx context.Context, folder *os.Root, name string) (nodelink.ExplorerEntry, error) {
	details, err := folder.Lstat(name)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	return c.glance(ctx).entry(folder.Name(), details), nil
}

func renameIn(folder *os.Root, from, to string) error {
	here, err := folder.Lstat(from)
	if err != nil {
		return err
	}
	there, err := folder.Lstat(to)
	switch {
	case err == nil && os.SameFile(here, there) && strings.EqualFold(from, to):
		return folder.Rename(from, to)
	case err == nil:
		return errExists
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	at := freename.Folder{Root: folder, Path: folder.Name()}
	return freename.Move(at, from, at, to)
}
