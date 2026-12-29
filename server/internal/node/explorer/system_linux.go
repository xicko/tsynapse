package explorer

import (
	"io/fs"
	"time"

	"golang.org/x/sys/unix"
)

func renameFresh(folder int, from, to string) error {
	return unix.Renameat2(folder, from, folder, to, unix.RENAME_NOREPLACE)
}

func asNumber(disk uint64) uint64 {
	return disk
}

func isMarkedHidden(fs.FileInfo) bool {
	return false
}

func madeAt(path string, _ fs.FileInfo) time.Time {
	var told unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &told); err != nil || told.Mask&unix.STATX_BTIME == 0 {
		return time.Time{}
	}
	return time.Unix(told.Btime.Sec, int64(told.Btime.Nsec))
}
