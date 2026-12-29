//go:build unix

package explorer

import "golang.org/x/sys/unix"

func mayWrite(folder string) bool {
	return unix.Access(folder, unix.W_OK) == nil
}
