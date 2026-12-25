package install

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/installed"
)

func (c Computer) Place() installed.Place {
	return installed.At(c.programs, c.system)
}

func (c Computer) program() string {
	return c.Place().Program()
}

func (c Computer) RunsInstalled() bool {
	return installed.IsSame(c.executable, c.program())
}

func (c Computer) UpdateRecord() string {
	return filepath.Join(c.folder(), installed.RecordName)
}

func (c Computer) LearnedKeys() string {
	return filepath.Join(c.folder(), installed.KeysName)
}

func (c Computer) placeProgram() error {
	if installed.IsSame(c.executable, c.program()) {
		return nil
	}
	if err := os.MkdirAll(c.programs, folderMode); err != nil {
		return fmt.Errorf("create the program folder: %w", err)
	}
	for _, left := range c.Place().Leftovers() {
		if !installed.IsSame(c.executable, left) {
			_ = os.Remove(left)
		}
	}
	if err := c.Place().Put(c.executable); err != nil {
		return err
	}
	return installed.Remove(c.UpdateRecord())
}

func (c Computer) discard(program string) error {
	err := c.remove(program)
	if err == nil || os.IsNotExist(err) {
		return nil
	}
	if c.system != "windows" {
		return err
	}
	away, err := installed.MoveAway(program)
	if err != nil {
		return fmt.Errorf("move the program away: %w", err)
	}
	for _, left := range []string{away, c.programs} {
		if err := c.atRestart(left); err != nil {
			return fmt.Errorf("remove %s at the next start of Windows: %w", left, err)
		}
	}
	return nil
}

func openFile(path string) (*os.File, error) {
	return os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
}
