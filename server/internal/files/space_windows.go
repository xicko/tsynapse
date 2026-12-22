package files

import (
	"fmt"
	"math"

	"golang.org/x/sys/windows"
)

func measureSpace(directory string) (space, error) {
	path, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return space{}, fmt.Errorf("read the files directory: %w", err)
	}
	var free, total uint64
	if err := windows.GetDiskFreeSpaceEx(path, &free, &total, nil); err != nil {
		return space{}, fmt.Errorf("measure the disk: %w", err)
	}
	return space{free: bounded(free), total: bounded(total)}, nil
}

func bounded(value uint64) int64 {
	if value > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(value)
}
