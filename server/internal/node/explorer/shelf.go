package explorer

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
)

type shelf interface {
	At(name string) string
	Lstat(name string) (fs.FileInfo, error)
	Names() ([]string, error)
	Enter(name string, seen fs.FileInfo) (shelf, error)
	IsMounted() bool
	Remove(name string, isFolder bool) error
	Close() error
}

type onDisk struct {
	freename.Folder

	closed []string
	ours   fs.FileInfo
}

func (w *worker) openDisk(path string) (onDisk, error) {
	folder, err := freename.Open(path)
	return onDisk{Folder: folder, closed: w.closed, ours: w.ours}, err
}

func (o onDisk) At(name string) string { return filepath.Join(o.Path, name) }

func (o onDisk) Lstat(name string) (fs.FileInfo, error) { return o.Root.Lstat(name) }

func (o onDisk) IsMounted() bool { return isMounted(o.Root) }

func (o onDisk) Remove(name string, _ bool) error { return o.Root.Remove(name) }

func (o onDisk) Names() ([]string, error) {
	opened, err := o.Root.Open(".")
	if err != nil {
		return nil, err
	}
	names, err := opened.Readdirnames(-1)
	if err == nil {
		names = withoutTwins(o.Root, opened, names)
	}
	return names, errors.Join(err, opened.Close())
}

func (o onDisk) Enter(name string, seen fs.FileInfo) (shelf, error) {
	inside, err := o.enter(name, seen)
	if err != nil {
		return nil, err
	}
	return inside, nil
}

func (o onDisk) enter(name string, seen fs.FileInfo) (onDisk, error) {
	if repositories.IsProtected(o.closed, o.At(name)) {
		return onDisk{}, errGuarded
	}
	if o.ours != nil && os.SameFile(seen, o.ours) {
		return onDisk{}, errOwnFolder
	}
	root, err := o.Root.OpenRoot(name)
	if err != nil {
		return onDisk{}, err
	}
	opened, err := root.Stat(".")
	switch {
	case err == nil && !os.SameFile(opened, seen):
		err = errMoved
	case err == nil && holdsSettings(root.Lstat):
		err = errOwnFolder
	}
	if err != nil {
		return onDisk{}, errors.Join(err, root.Close())
	}
	return onDisk{Folder: freename.Folder{Root: root, Path: o.At(name)}, closed: o.closed, ours: o.ours}, nil
}
