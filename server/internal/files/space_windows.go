package files

import (
	"fmt"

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
