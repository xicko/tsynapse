//go:build unix

package freename

import (
	"errors"

	"golang.org/x/sys/unix"
)

func move(from Folder, name string, to Folder, as string) error {
	return between(from, to, func(here, there int) error {
		err := withoutReplacing(here, name, there, as)
		if errors.Is(err, errors.ErrUnsupported) || errors.Is(err, unix.EINVAL) {
			return unix.Renameat(here, name, there, as)
		}
		return err
	})
}

func replace(from Folder, name string, to Folder, as string) error {
	return between(from, to, func(here, there int) error { return unix.Renameat(here, name, there, as) })
}

func between(from, to Folder, act func(here, there int) error) error {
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
	return act(int(source.Fd()), int(target.Fd()))
}

func IsOtherDisk(err error) bool {
	return errors.Is(err, unix.EXDEV)
}
