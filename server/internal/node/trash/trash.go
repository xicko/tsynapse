package trash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/freename"
)

const (
	privateFolder = 0o700
	privateFile   = 0o600
	mostNames     = 100
)

var (
	ErrNone     = errors.New("this disk has no trash")
	ErrInTrash  = errors.New("it is in the trash already")
	ErrHolds    = errors.New("the trash lies in it")
	errNoFolder = fmt.Errorf("%w that belongs to this account", ErrNone)
)

type Thrown struct {
	From string `json:"from"`
	Kept string `json:"kept"`
	Note string `json:"note,omitempty"`
}

func Back(thrown Thrown) error {
	from, err := freename.Open(filepath.Dir(thrown.Kept))
	if err != nil {
		return err
	}
	defer func() { _ = from.Close() }()
	to, err := freename.Open(filepath.Dir(thrown.From))
	if err != nil {
		return err
	}
	defer func() { _ = to.Close() }()
	if err := freename.Move(from, filepath.Base(thrown.Kept), to, filepath.Base(thrown.From)); err != nil {
		return err
	}
	if thrown.Note == "" {
		return nil
	}
	if err := os.Remove(thrown.Note); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the note of the trash: %w", err)
	}
	return nil
}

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
