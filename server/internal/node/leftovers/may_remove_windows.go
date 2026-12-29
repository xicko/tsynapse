package leftovers

import "io/fs"

func mayRemove(fs.FileInfo) bool { return false }
