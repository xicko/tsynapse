package room

import (
	"path/filepath"
	"runtime"

	"github.com/xicko/tsynapse/server/internal/node/repositories"
)

var macAsksBefore = []string{
	"Desktop", "Documents", "Downloads", "Movies", "Music", "Pictures", "Public",
	"Library/Application Support/AddressBook",
	"Library/Calendars",
	"Library/CloudStorage",
	"Library/Containers",
	"Library/Daemon Containers",
	"Library/Group Containers",
	"Library/Mobile Documents",
}

func guarded(home string) []string {
	if runtime.GOOS != "darwin" || repositories.MayReadAll() {
		return nil
	}
	return below(home, macAsksBefore)
}

func below(home string, names []string) []string {
	folders := make([]string, 0, len(names))
	for _, name := range names {
		folders = append(folders, filepath.Join(home, filepath.FromSlash(name)))
	}
	return folders
}
