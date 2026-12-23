package notifications

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	entrySuffix  = ".desktop"
	entryGroup   = "[Desktop Entry]"
	longestEntry = 256 << 10
)

type appNames []fs.FS

func installedApps() appNames {
	own := os.Getenv("XDG_DATA_HOME")
	if home, err := os.UserHomeDir(); own == "" && err == nil {
		own = filepath.Join(home, ".local", "share")
	}
	shared := os.Getenv("XDG_DATA_DIRS")
	if shared == "" {
		shared = "/usr/local/share:/usr/share"
	}
	var names appNames
	for _, folder := range append([]string{own}, filepath.SplitList(shared)...) {
		if filepath.IsAbs(folder) {
			names = append(names, os.DirFS(filepath.Join(folder, "applications")))
		}
	}
	return names
}

func entryID(name string) string {
	name = strings.TrimSpace(name)
	return strings.TrimSuffix(name[strings.LastIndex(name, "/")+1:], entrySuffix)
}

func (a appNames) nameOf(appID string) string {
	if appID == "" {
		return ""
	}
	for _, folder := range a {
		if name := readName(folder, appID+entrySuffix); name != "" {
			return name
		}
	}
	return ""
}

func readName(folder fs.FS, file string) string {
	entry, err := folder.Open(file)
	if err != nil {
		return ""
	}
	defer func() { _ = entry.Close() }()
	text, err := io.ReadAll(io.LimitReader(entry, longestEntry))
	if err != nil {
		return ""
	}
	group := ""
	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			group = line
		}
		key, value, _ := strings.Cut(line, "=")
		if group == entryGroup && strings.TrimSpace(key) == "Name" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
