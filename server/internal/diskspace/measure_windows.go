package diskspace

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func Measure(directory string) (Space, error) {
	path, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return Space{}, fmt.Errorf("read the directory: %w", err)
	}
	var free, total uint64
	if err := windows.GetDiskFreeSpaceEx(path, &free, &total, nil); err != nil {
		return Space{}, fmt.Errorf("measure the disk: %w", err)
	}
	return Space{Free: bounded(free), Total: bounded(total)}, nil
}
