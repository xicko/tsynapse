//go:build unix

package explorer

import (
	"errors"
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func mayWrite(folder string) bool {
	return unix.Access(folder, unix.W_OK) == nil
}

func diskOf(details fs.FileInfo) uint64 {
	told, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return 0
	}
	return asNumber(told.Dev)
}

func isNotEmpty(err error) bool {
	return errors.Is(err, unix.ENOTEMPTY)
}

func isFull(err error) bool {
	return errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT)
}

func isInUse(err error) bool {
	return errors.Is(err, unix.EBUSY) || errors.Is(err, unix.ETXTBSY)
}

func numberOf(details fs.FileInfo) uint64 {
	told, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return 0
	}
	return told.Ino
}

func syncFolder(folder *os.Root) error {
	opened, err := folder.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = opened.Close() }()
	if err := opened.Sync(); err != nil && !errors.Is(err, unix.EINVAL) && !errors.Is(err, errors.ErrUnsupported) {
		return err
	}
	return nil
}
