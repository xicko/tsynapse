package freename

import (
	"errors"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func move(from Folder, name string, to Folder, as string) error {
	before, err := windows.UTF16PtrFromString(filepath.Join(from.Path, name))
	if err != nil {
		return err
	}
	after, err := windows.UTF16PtrFromString(filepath.Join(to.Path, as))
	if err != nil {
		return err
	}
	return windows.MoveFileEx(before, after, 0)
}

func IsOtherDisk(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SAME_DEVICE)
}
