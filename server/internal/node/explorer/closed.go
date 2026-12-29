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

func isNameOfOurs(name string) bool {
	return isOurs(name) || slices.Contains(settingsOfOurs, strings.ToLower(name))
}

func keptFolders(home, own string) []string {
	kept := []string{own, filepath.Join(home, foldersOfOurs[0])}
	if settings, err := os.UserConfigDir(); err == nil {
		kept = append(kept, filepath.Join(settings, foldersOfOurs[1]))
	}
	return kept
}

func (c computer) holdsKept(real string) bool {
	entry, err := os.Lstat(real)
	if err != nil || !entry.IsDir() {
		return false
	}
	return slices.ContainsFunc(c.kept, func(folder string) bool {
		at, err := filepath.EvalSymlinks(folder)
		for ; err == nil; at = filepath.Dir(at) {
			above, err := os.Lstat(at)
			if err == nil && os.SameFile(above, entry) {
				return true
			}
			if at == filepath.Dir(at) {
				return false
			}
		}
		return false
	})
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
