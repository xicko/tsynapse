//go:build unix

package backup

import (
	"io/fs"
	"syscall"
)

func isShared(information fs.FileInfo) bool {
	details, known := information.Sys().(*syscall.Stat_t)
	return !known || details.Nlink > 1
}
