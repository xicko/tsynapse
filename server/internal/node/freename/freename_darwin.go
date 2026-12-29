package freename

import "golang.org/x/sys/unix"

func withoutReplacing(here int, name string, there int, as string) error {
	return unix.RenameatxNp(here, name, there, as, unix.RENAME_EXCL)
}
