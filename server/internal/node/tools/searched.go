package tools

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func LogTo(logger *slog.Logger) {
	finder := usual()
	finder.mutex.Lock()
	defer finder.mutex.Unlock()
	finder.logger = logger
}

func (f *finder) tellMissing(name string, more []string) {
	if filepath.Base(name) != name {
		return
	}
	searched := slices.Concat(absolute(os.Getenv("PATH")), f.known(), more)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.logger == nil || f.told[name] {
		return
	}
	f.told[name] = true
	var folders []string
	for _, folder := range searched {
		if folder = withoutHome(folder, f.home); !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}
	f.logger.Info("a program was not found", "program", name, "folders", strings.Join(folders, ", "))
}

func withoutHome(folder, home string) string {
	folder, home = filepath.Clean(folder), filepath.Clean(home)
	if !filepath.IsAbs(home) || filepath.Dir(home) == home || len(folder) < len(home) || !strings.EqualFold(folder[:len(home)], home) {
		return folder
	}
	if rest := folder[len(home):]; rest == "" || os.IsPathSeparator(rest[0]) {
		return "~" + rest
	}
	return folder
}
