//go:build unix

package leftovers

import (
	"io/fs"
	"syscall"
)

const blockSize = 512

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
