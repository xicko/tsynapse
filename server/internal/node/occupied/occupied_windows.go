package occupied

import (
	"io/fs"
	"syscall"
)

const (
	offline        = 0x1000
	recallOnOpen   = 0x40000
	recallOnAccess = 0x400000
)

type Inode struct{ Device uint64 }

func By(details fs.FileInfo) (bytes int64, place Inode, names uint64) {
	known, isKnown := details.Sys().(*syscall.Win32FileAttributeData)
	if isKnown && known.FileAttributes&(offline|recallOnOpen|recallOnAccess) != 0 {
		return 0, Inode{}, 1
	}
	return details.Size(), Inode{}, 1
}
