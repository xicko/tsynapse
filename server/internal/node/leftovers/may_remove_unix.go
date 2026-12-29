//go:build unix

package leftovers

import (
	"io/fs"
	"os"
	"syscall"
)

const ownerMayChange = 0o200

func mayRemove(details fs.FileInfo) bool {
	known, isKnown := details.Sys().(*syscall.Stat_t)
	return isKnown && int64(known.Uid) == int64(os.Getuid()) && (!details.IsDir() || details.Mode()&ownerMayChange != 0)
}
