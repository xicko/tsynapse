package explorer

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/node/servers"
)

type shelf interface {
	At(name string) string
	Lstat(name string) (fs.FileInfo, error)
	LstatAt(path string) (fs.FileInfo, error)
	IsSame(one, other fs.FileInfo) bool
	Names() ([]string, error)
	Enter(name string, seen fs.FileInfo) (shelf, error)
	IsMounted() bool
	Read(name string, seen fs.FileInfo, from start) (io.ReadCloser, error)
	GoesOn() bool
	Write(name string, one servers.Upload) error
	Settle(part, as string, replaces bool) error
	Dress(name string, mode fs.FileMode, changed time.Time)
	Mkdir(name string) error
	Remove(name string, isFolder bool) error
	RemoveAt(path string) error
	Close() error
}

type onDisk struct {
	freename.Folder

	closed []string
	ours   fs.FileInfo
}

func (c computer) openDisk(path string) (onDisk, error) {
	folder, err := freename.Open(path)
	ours, _ := os.Stat(c.own)
	return onDisk{Folder: folder, closed: c.guarded(), ours: ours}, err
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

func (o onDisk) LstatAt(path string) (fs.FileInfo, error) { return os.Lstat(path) }

func (o onDisk) IsSame(one, other fs.FileInfo) bool { return os.SameFile(one, other) }

func (o onDisk) RemoveAt(path string) error { return os.Remove(path) }

func (o onDisk) Mkdir(name string) error { return o.Root.Mkdir(name, storeMode) }

func (o onDisk) Settle(part, as string, replaces bool) error {
	if replaces {
		return o.Root.Rename(part, as)
	}
	return freename.Move(o.Folder, part, o.Folder, as)
}

func (o onDisk) Dress(name string, mode fs.FileMode, changed time.Time) {
	_ = o.Root.Chmod(name, mode)
	_ = o.Root.Chtimes(name, changed, changed)
}

func (onDisk) GoesOn() bool { return true }

func (o onDisk) Read(name string, seen fs.FileInfo, from start) (io.ReadCloser, error) {
	file, err := o.Root.Open(name)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err == nil && !os.SameFile(opened, seen) {
		err = errMoved
	}
	if err == nil && from.at > 0 {
		if _, err = file.Seek(from.at-int64(len(from.end)), io.SeekStart); err == nil {
			err = from.follows(file)
		}
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func (o onDisk) Write(name string, one servers.Upload) error {
	ways := os.O_CREATE | os.O_EXCL | os.O_WRONLY
	if one.At > 0 {
		ways = os.O_WRONLY
	}
	file, err := o.Root.OpenFile(name, ways, partMode)
	if err != nil {
		return err
	}
	if one.At > 0 {
		if err = file.Truncate(one.At); err == nil {
			_, err = file.Seek(one.At, io.SeekStart)
		}
	}
	if err == nil {
		buffer := make([]byte, copyBuffer)
		err = one.InPieces(func(piece io.Reader) error {
			_, err := io.CopyBuffer(struct{ io.Writer }{file}, piece, buffer)
			return err
		})
	}
	if err == nil && one.IsOnlyCopy {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	o.Dress(name, one.Mode, one.Changed)
	return nil
}
