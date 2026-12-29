package freename

import (
	"errors"
	"io/fs"
	"os"
)

type Folder struct {
	Root *os.Root
	Path string
}

func Open(path string) (Folder, error) {
	root, err := os.OpenRoot(path)
	return Folder{Root: root, Path: path}, err
}

func (f Folder) Close() error {
	return f.Root.Close()
}

func Replace(from Folder, name string, to Folder, as string) error {
	return replace(from, name, to, as)
}

func Move(from Folder, name string, to Folder, as string) error {
	if _, err := to.Root.Lstat(as); err == nil {
		return fs.ErrExist
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return move(from, name, to, as)
}
