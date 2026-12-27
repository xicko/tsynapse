package repositories

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func Around(folder string) string {
	top, isInside := Top(folder)
	if !isInside {
		return filepath.Clean(folder)
	}
	if found, err := os.Stat(filepath.Join(top, marker)); err == nil && !found.IsDir() {
		return mainFolder(top)
	}
	return top
}

func Top(folder string) (top string, isInside bool) {
	for top = filepath.Clean(folder); ; top = filepath.Dir(top) {
		if _, err := os.Stat(filepath.Join(top, marker)); err == nil {
			return top, true
		}
		if filepath.Dir(top) == top {
			return "", false
		}
	}
}

func mainFolder(worktree string) string {
	private, isNamed := privateFolder(worktree)
	if !isNamed {
		return worktree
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

func MadeAt(worktree string) time.Time {
	private, isNamed := privateFolder(worktree)
	if !isNamed {
		return time.Time{}
	}
	made, err := os.Lstat(filepath.Join(private, "commondir"))
	if err != nil {
		return time.Time{}
	}
	return made.ModTime()
}

func privateFolder(worktree string) (private string, isNamed bool) {
	private, isNamed = strings.CutPrefix(lineOf(worktree, marker), "gitdir: ")
	if isNamed && !filepath.IsAbs(private) {
		private = filepath.Join(worktree, private)
	}
	return private, isNamed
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
