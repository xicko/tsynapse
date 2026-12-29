package explorer

import (
	"io/fs"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func asNumber[Number int32 | uint64](disk Number) uint64 {
	return uint64(disk)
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

func isMounted(*os.Root) bool {
	return false
}
