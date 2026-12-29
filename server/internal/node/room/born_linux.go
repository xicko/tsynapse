package room

import (
	"io/fs"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func bornAfter(moment time.Time, path string, details fs.FileInfo) bool {
	known, isKnown := details.Sys().(*syscall.Stat_t)
	if isKnown && time.Unix(known.Ctim.Unix()).Before(moment) {
		return false
	}
	var told unix.Statx_t
	err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &told)
	if err != nil || told.Mask&unix.STATX_BTIME == 0 {
		return details.ModTime().After(moment)
	}
	return time.Unix(told.Btime.Sec, int64(told.Btime.Nsec)).After(moment)
}
