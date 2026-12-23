//go:build linux || darwin

package diskspace

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func Measure(directory string) (Space, error) {
	var statistics unix.Statfs_t
	if err := unix.Statfs(directory, &statistics); err != nil {
		return Space{}, fmt.Errorf("measure the disk: %w", err)
	}
	size := blockSize(statistics)
	return Space{Free: bytesIn(statistics.Bavail, size), Total: bytesIn(statistics.Blocks, size)}, nil
}
