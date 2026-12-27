//go:build unix

package leftovers

import (
	"io/fs"
	"os"
	"syscall"
)

const (
	blockSize      = 512
	ownerMayChange = 0o200
)

type inode struct{ device, number uint64 }

func roomOf(details fs.FileInfo) (bytes int64, place inode, names uint64) {
	known, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return details.Size(), inode{}, 1
	}
	return known.Blocks * blockSize, inode{device: wide(known.Dev), number: known.Ino}, wide(known.Nlink)
}

func wide[Number int32 | uint16 | uint32 | uint64](number Number) uint64 {
	return uint64(number)
}

func mayRemove(details fs.FileInfo) bool {
	known, isKnown := details.Sys().(*syscall.Stat_t)
	return isKnown && int64(known.Uid) == int64(os.Getuid()) && (!details.IsDir() || details.Mode()&ownerMayChange != 0)
}
