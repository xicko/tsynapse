package room

import (
	"io/fs"
	"syscall"
	"time"
)

func bornAfter(moment time.Time, _ string, details fs.FileInfo) bool {
	known, isKnown := details.Sys().(*syscall.Win32FileAttributeData)
	if !isKnown {
		return details.ModTime().After(moment)
	}
	return time.Unix(0, known.CreationTime.Nanoseconds()).After(moment)
}
