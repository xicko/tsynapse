package repositories

import (
	"os"
	"path/filepath"
	"strings"
)

func Around(folder string) string {
	folder = filepath.Clean(folder)
	for place := folder; ; place = filepath.Dir(place) {
		found, err := os.Stat(filepath.Join(place, marker))
		switch {
		case err == nil && found.IsDir():
			return place
		case err == nil:
			return mainFolder(place)
		case filepath.Dir(place) == place:
			return folder
		}
	}
}

func mainFolder(worktree string) string {
	private, isNamed := strings.CutPrefix(lineOf(worktree, marker), "gitdir: ")
	if !isNamed {
		return worktree
	}
	if !filepath.IsAbs(private) {
		private = filepath.Join(worktree, private)
	}
	common := lineOf(private, "commondir")
	if common == "" {
		return worktree
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(private, common)
	}
	if filepath.Base(common) != marker {
		return common
	}
	return filepath.Dir(common)
}

func lineOf(folder, name string) string {
	place, err := os.OpenRoot(folder)
	if err != nil {
		return ""
	}
	defer func() { _ = place.Close() }()
	content, err := place.ReadFile(name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}
