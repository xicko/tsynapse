//go:build unix

package occupied

import (
	"io/fs"
	"syscall"
)

const blockSize = 512

type Inode struct{ Device, number uint64 }

func By(details fs.FileInfo) (bytes int64, place Inode, names uint64) {
	known, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return details.Size(), Inode{}, 1
	}
	return known.Blocks * blockSize, Inode{Device: wide(known.Dev), number: known.Ino}, wide(known.Nlink)
}

func wide[Number int32 | uint16 | uint32 | uint64](number Number) uint64 {
	return uint64(number)
}
