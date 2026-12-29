//go:build unix

package freename

import (
	"errors"

	"golang.org/x/sys/unix"
)

func move(from Folder, name string, to Folder, as string) error {
	source, err := from.Root.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	target, err := to.Root.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = target.Close() }()
	here, there := int(source.Fd()), int(target.Fd())
	err = withoutReplacing(here, name, there, as)
	if errors.Is(err, errors.ErrUnsupported) || errors.Is(err, unix.EINVAL) {
		return unix.Renameat(here, name, there, as)
	}
	return err
}

func IsOtherDisk(err error) bool {
	return errors.Is(err, unix.EXDEV)
}
