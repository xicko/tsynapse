package explorer

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func mayWrite(folder string) bool {
	entry, err := os.Stat(folder)
	return err == nil && entry.Mode().Perm()&anyWrite != 0
}

func isMarkedHidden(details fs.FileInfo) bool {
	told, isKnown := details.Sys().(*syscall.Win32FileAttributeData)
	return isKnown && told.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}

func madeAt(_ string, details fs.FileInfo) time.Time {
	told, isKnown := details.Sys().(*syscall.Win32FileAttributeData)
	if !isKnown {
		return time.Time{}
	}
	return time.Unix(0, told.CreationTime.Nanoseconds())
}

func diskOf(fs.FileInfo) uint64 {
	return 0
}

func isNotEmpty(err error) bool {
	return errors.Is(err, windows.ERROR_DIR_NOT_EMPTY)
}

func isFull(err error) bool {
	return errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL)
}

func isInUse(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}

func isNotKnownThere(error) bool {
	return false
}

func moveWithoutReplacing(folder *os.Root, from, to string) error {
	before, err := windows.UTF16PtrFromString(filepath.Join(folder.Name(), from))
	if err != nil {
		return err
	}
	after, err := windows.UTF16PtrFromString(filepath.Join(folder.Name(), to))
	if err != nil {
		return err
	}
	return windows.MoveFileEx(before, after, 0)
}

func numberOf(fs.FileInfo) uint64 {
	return 0
}
