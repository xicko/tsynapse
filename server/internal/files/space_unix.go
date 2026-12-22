//go:build linux || darwin

package files

import (
	"fmt"
	"math"

	"golang.org/x/sys/unix"
)

func measureSpace(directory string) (space, error) {
	var statistics unix.Statfs_t
	if err := unix.Statfs(directory, &statistics); err != nil {
		return space{}, fmt.Errorf("measure the disk: %w", err)
	}
	return space{
		free:  bytesIn(statistics.Bavail, statistics.Bsize),
		total: bytesIn(statistics.Blocks, statistics.Bsize),
	}, nil
}

func bytesIn[Size uint32 | int64](blocks uint64, size Size) int64 {
	if blocks > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(blocks) * int64(size)
}
