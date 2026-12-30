//go:build !darwin

package trash

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/freename"
)

const (
	privateFolder = 0o700
	privateFile   = 0o600
	mostNames     = 100
)

func each(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown Thrown, err error), put func(path string) (Thrown, error)) {
	for _, path := range paths {
		if ctx.Err() != nil {
			return
		}
		if err := check(path); err != nil {
			tell(path, Thrown{}, err)
			continue
		}
		thrown, err := put(path)
		if freename.IsOtherDisk(err) {
			err = ErrNone
		}
		tell(path, thrown, err)
	}
}

func put(path string, into freename.Folder, name string) error {
	from, err := freename.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = from.Close() }()
	return freename.Move(from, filepath.Base(path), into, name)
}

func writeNote(folder *os.Root, name string, content []byte) error {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, privateFile)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, folder.Remove(name))
	}
	return nil
}
