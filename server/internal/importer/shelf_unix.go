//go:build unix

package importer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

func isOwn(information fs.FileInfo) bool {
	owner, known := information.Sys().(*syscall.Stat_t)
	return !known || int64(owner.Uid) == int64(os.Geteuid())
}

func (s *shelf) syncDirectory() error {
	directory, err := s.root.Open(".")
	if err != nil {
		return fmt.Errorf("open TSYN_FILES_DIR: %w", err)
	}
	if err := errors.Join(directory.Sync(), directory.Close()); err != nil {
		return fmt.Errorf("save TSYN_FILES_DIR: %w", err)
	}
	return nil
}
