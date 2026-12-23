package backup

import "io/fs"

func isShared(fs.FileInfo) bool {
	return true
}
