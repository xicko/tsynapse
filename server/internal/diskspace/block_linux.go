package diskspace

import "golang.org/x/sys/unix"

func blockSize(statistics unix.Statfs_t) int64 {
	return unitOf(statistics.Frsize, statistics.Bsize)
}
