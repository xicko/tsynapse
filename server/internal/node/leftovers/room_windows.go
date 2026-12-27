package leftovers

import "io/fs"

type inode struct{}

func roomOf(details fs.FileInfo) (bytes int64, place inode, names uint64) {
	return details.Size(), inode{}, 1
}

func mayRemove(fs.FileInfo) bool { return false }
