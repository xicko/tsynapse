//go:build linux || darwin

package files

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func measureSpace(directory string) (space, error) {
	var statistics unix.Statfs_t
	if err := unix.Statfs(directory, &statistics); err != nil {
		return space{}, fmt.Errorf("measure the disk: %w", err)
	}
	size := blockSize(statistics)
	return space{free: bytesIn(statistics.Bavail, size), total: bytesIn(statistics.Blocks, size)}, nil
}
