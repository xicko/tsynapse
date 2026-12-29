package explorer

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var (
	settingsOfOurs = []string{"hub.env", "node.env"}
	foldersOfOurs  = []string{".tsynapse-release", "com.xicko.tsynapse.desktop"}
)

func isOurs(name string) bool {
	name = strings.ToLower(name)
	return slices.ContainsFunc(foldersOfOurs, func(ours string) bool { return name == ours || strings.HasPrefix(name, ours+".") })
}

func holdsSettings(folder string) bool {
	return slices.ContainsFunc(settingsOfOurs, func(name string) bool {
		_, err := os.Lstat(filepath.Join(folder, name))
		return err == nil
	})
}

func (c computer) refuseOwn(real string) error {
	own, err := os.Stat(c.own)
	isThere := err == nil
	for at := real; ; at = filepath.Dir(at) {
		if entry, err := os.Lstat(at); err == nil && isThere && os.SameFile(entry, own) {
			return errOwnFolder
		}
		if isOurs(filepath.Base(at)) || holdsSettings(at) {
			return errOwnFolder
		}
		if at == filepath.Dir(at) {
			return nil
		}
	}
}
