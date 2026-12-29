package explorer

import (
	"io/fs"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func renameFresh(folder int, from, to string) error {
	return unix.RenameatxNp(folder, from, folder, to, unix.RENAME_EXCL)
}

func asNumber(disk int32) uint64 {
	return uint64(uint32(disk))
}

func isMarkedHidden(details fs.FileInfo) bool {
	told, isKnown := details.Sys().(*syscall.Stat_t)
	return isKnown && told.Flags&unix.UF_HIDDEN != 0
}

func madeAt(_ string, details fs.FileInfo) time.Time {
	told, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return time.Time{}
	}
	return time.Unix(told.Birthtimespec.Unix())
}
