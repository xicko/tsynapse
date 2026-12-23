package install

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	unfinishedSuffix = ".new"
	replacedSuffix   = ".old-"
)

func (c Computer) placeProgram() error {
	target := c.program()
	if isSameFile(c.executable, target) {
		return nil
	}
	if err := os.MkdirAll(c.programs, folderMode); err != nil {
		return fmt.Errorf("create the program folder: %w", err)
	}
	c.discardReplaced()
	unfinished := target + unfinishedSuffix
	if err := copyProgram(c.executable, unfinished); err != nil {
		return errors.Join(fmt.Errorf("copy the program: %w", err), removeFile(unfinished))
	}
	if c.system == "windows" {
		if _, err := moveAway(target); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("move the old program away: %w", err)
		}
	}
	if err := os.Rename(unfinished, target); err != nil {
		return fmt.Errorf("put the program in place: %w", err)
	}
	return nil
}

func moveAway(program string) (string, error) {
	away := program + replacedSuffix + strconv.FormatInt(time.Now().UnixNano(), 36)
	return away, os.Rename(program, away)
}

func (c Computer) discard(program string) error {
	err := c.remove(program)
	if err == nil || os.IsNotExist(err) {
		return nil
	}
	if c.system != "windows" {
		return err
	}
	away, err := moveAway(program)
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
	folder, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = folder.Close() }()
	return folder.Open(filepath.Base(path))
}

func isSameFile(left, right string) bool {
	one, err := os.Stat(left)
	if err != nil {
		return false
	}
	other, err := os.Stat(right)
	return err == nil && os.SameFile(one, other)
}

func copyProgram(from, to string) (err error) {
	real, err := filepath.EvalSymlinks(from)
	if err != nil {
		return err
	}
	source, err := openFile(real)
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	if err := removeFile(to); err != nil {
		return err
	}
	folder, err := os.OpenRoot(filepath.Dir(to))
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	target, err := folder.OpenFile(filepath.Base(to), os.O_CREATE|os.O_EXCL|os.O_WRONLY, programMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, target.Close()) }()
	if _, err := io.Copy(target, source); err != nil {
		return err
	}
	return target.Sync()
}

func (c Computer) replacedPrograms() []string {
	left, err := filepath.Glob(c.program() + replacedSuffix + "*")
	if err != nil {
		return nil
	}
	return left
}

func (c Computer) discardReplaced() {
	for _, path := range c.replacedPrograms() {
		_ = os.Remove(path)
	}
}
