package explorer

import (
	"io/fs"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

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

func isMounted(folder *os.Root) bool {
	opened, err := folder.Open(".")
	if err != nil {
		return false
	}
	defer func() { _ = opened.Close() }()
	var told unix.Statx_t
	err = unix.Statx(int(opened.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_TYPE, &told)
	return err == nil && told.Attributes&unix.STATX_ATTR_MOUNT_ROOT != 0
}
