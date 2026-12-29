package room

import (
	"io/fs"
	"syscall"
	"time"
)

func bornAfter(moment time.Time, _ string, details fs.FileInfo) bool {
	known, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown {
		return details.ModTime().After(moment)
	}
	return time.Unix(known.Birthtimespec.Unix()).After(moment)
}
