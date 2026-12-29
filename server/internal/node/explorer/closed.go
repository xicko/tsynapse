package explorer

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

var (
	settingsOfOurs = []string{"hub.env", "node.env", passwordsFile}
	foldersOfOurs  = []string{".tsynapse-release", "com.xicko.tsynapse.desktop"}
)

func folded(name string) string {
	return strings.ToLower(strings.ToUpper(strings.Map(func(one rune) rune {
		if unicode.Is(unicode.Cf, one) {
			return -1
		}
		return one
	}, name)))
}

func isOurs(name string) bool {
	name, _, _ = strings.Cut(folded(name), ":")
	name = strings.TrimRight(name, ". ")
	return slices.ContainsFunc(foldersOfOurs, func(ours string) bool { return name == ours || strings.HasPrefix(name, ours+".") })
}

func isNameOfOurs(name string) bool {
	return isOurs(name) || slices.Contains(settingsOfOurs, folded(name))
}

func keptFolders(home, own string) []string {
	kept := []string{own, filepath.Join(home, foldersOfOurs[0])}
	if settings, err := os.UserConfigDir(); err == nil {
		kept = append(kept, filepath.Join(settings, foldersOfOurs[1]))
	}
	return kept
}

func holds(real string, folders []string) bool {
	entry, err := os.Lstat(real)
	if err != nil || !entry.IsDir() {
		return false
	}
	return slices.ContainsFunc(folders, func(folder string) bool {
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

func holdsSettings(look func(name string) (fs.FileInfo, error)) bool {
	return slices.ContainsFunc(settingsOfOurs, func(name string) bool {
		_, err := look(name)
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
		if isOurs(filepath.Base(at)) || holdsSettings(func(name string) (fs.FileInfo, error) { return os.Lstat(filepath.Join(at, name)) }) {
			return errOwnFolder
		}
		if at == filepath.Dir(at) {
			return nil
		}
	}
}
