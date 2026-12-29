package freename

import (
	"errors"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func move(from Folder, name string, to Folder, as string) error {
	return rename(from, name, to, as, 0)
}

func replace(from Folder, name string, to Folder, as string) error {
	return rename(from, name, to, as, windows.MOVEFILE_REPLACE_EXISTING)
}

func rename(from Folder, name string, to Folder, as string, how uint32) error {
	before, err := windows.UTF16PtrFromString(filepath.Join(from.Path, name))
	if err != nil {
		return err
	}
	after, err := windows.UTF16PtrFromString(filepath.Join(to.Path, as))
	if err != nil {
		return err
	}
	return windows.MoveFileEx(before, after, how)
}

func IsOtherDisk(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SAME_DEVICE)
}
