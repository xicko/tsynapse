package explorer

import (
	"io/fs"
	"os"
	"syscall"
	"time"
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

func numberOf(fs.FileInfo) uint64 {
	return 0
}
