package diskspace

import "golang.org/x/sys/unix"

func blockSize(statistics unix.Statfs_t) int64 {
	return int64(statistics.Bsize)
}
