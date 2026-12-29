//go:build unix

package explorer

import (
	"io/fs"
	"syscall"

	"golang.org/x/sys/unix"
)

func mayWrite(folder string) bool {
	return unix.Access(folder, unix.W_OK) == nil
}

func numberOf(details fs.FileInfo) uint64 {
	told, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return 0
	}
	return told.Ino
}
