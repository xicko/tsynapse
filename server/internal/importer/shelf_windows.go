package importer

import "io/fs"

func isOwn(fs.FileInfo) bool {
	return true
}

func (s *shelf) syncDirectory() error {
	return nil
}
