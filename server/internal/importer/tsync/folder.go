package tsync

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Folder struct {
	Path string
}

func (f Folder) Open(_ context.Context, file File) (io.ReadCloser, error) {
	root, err := os.OpenRoot(f.Path)
	if err != nil {
		return nil, ErrNoStorage
	}
	defer root.Close()
	name := filepath.Clean(strings.TrimLeft(file.Path, `/\`))
	if !filepath.IsLocal(name) || strings.ContainsRune(name, 0) {
		return nil, ErrOutside
	}
	information, err := root.Lstat(name)
	if err != nil {
		return nil, problemWith(err)
	}
	if !information.Mode().IsRegular() {
		return nil, ErrNotAFile
	}
	content, err := root.Open(name)
	if err != nil {
		return nil, problemWith(err)
	}
	opened, err := content.Stat()
	if err != nil || !os.SameFile(information, opened) {
		return nil, errors.Join(ErrUnreadable, content.Close())
	}
	return content, nil
}

func problemWith(err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ErrGone
	case strings.Contains(err.Error(), "escapes from parent"):
		return ErrOutside
	default:
		return ErrUnreadable
	}
}
