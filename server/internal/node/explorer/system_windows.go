package explorer

import (
	"errors"
	"io/fs"
	"os"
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

func numberOf(fs.FileInfo) uint64 {
	return 0
}

func isMounted(*os.Root) bool {
	return false
}

func syncFolder(*os.Root) error {
	return nil
}
