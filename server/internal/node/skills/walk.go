package skills

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	deepest      = 6
	skillEntries = 2000
	knownEntries = 5000
)

var scriptEndings = []string{
	".sh", ".bash", ".zsh", ".fish", ".py", ".js", ".mjs", ".cjs", ".ts", ".rb", ".pl", ".php", ".lua",
	".ps1", ".bat", ".cmd", ".exe", ".applescript", ".scpt",
}

type held struct {
	bytes     int64
	scripts   bool
	nested    bool
	isPartial bool
}

func measure(folder string) held {
	var all held
	isWhole := walk(folder, skillEntries, func(path string, entry fs.DirEntry) bool {
		if !entry.Type().IsRegular() {
			return true
		}
		information, err := entry.Info()
		if err != nil {
			return true
		}
		all.bytes += information.Size()
		all.scripts = all.scripts || isScript(path, information.Mode())
		all.nested = all.nested || entry.Name() == fileName && filepath.Dir(path) != folder && !isInHidden(folder, path)
		return true
	})
	all.isPartial = !isWhole
	return all
}

func isScript(path string, mode fs.FileMode) bool {
	ending := strings.ToLower(filepath.Ext(path))
	return slices.Contains(scriptEndings, ending) || mode.Perm()&0o111 != 0 && ending != ".md"
}

func isInHidden(folder, path string) bool {
	below, err := filepath.Rel(folder, filepath.Dir(path))
	return err == nil && slices.ContainsFunc(strings.Split(below, string(filepath.Separator)), func(part string) bool {
		return strings.HasPrefix(part, ".") && part != "."
	})
}

func walk(root string, most int, visit func(path string, entry fs.DirEntry) bool) (isWhole bool) {
	type place struct {
		path  string
		depth int
	}
	isWhole = true
	for waiting := []place{{path: root}}; len(waiting) > 0; waiting = waiting[1:] {
		here := waiting[0]
		entries, err := os.ReadDir(here.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if most--; most < 0 {
				return false
			}
			path := filepath.Join(here.path, entry.Name())
			if !visit(path, entry) {
				return false
			}
			if !isFolder(path, entry) {
				continue
			}
			if here.depth == deepest {
				isWhole = false
				continue
			}
			waiting = append(waiting, place{path: path, depth: here.depth + 1})
		}
	}
	return isWhole
}

func isFolder(path string, entry fs.DirEntry) bool {
	if entry.Type()&fs.ModeSymlink == 0 {
		return entry.IsDir()
	}
	information, err := os.Stat(path)
	return err == nil && information.IsDir()
}
