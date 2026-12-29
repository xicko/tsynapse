package trash

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/freename"
)

var (
	ErrNone    = errors.New("this disk has no trash")
	ErrInTrash = errors.New("it is in the trash already")
	ErrHolds   = errors.New("the trash lies in it")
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
