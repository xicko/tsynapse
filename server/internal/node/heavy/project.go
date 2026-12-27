package heavy

import (
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/running"
)

const (
	repository     = ".git"
	longestProject = 40
)

func project() string {
	folder, err := os.Getwd()
	if err != nil {
		return ""
	}
	return projectOf(folder)
}

func projectOf(folder string) string {
	for above := folder; ; above = filepath.Dir(above) {
		if _, err := os.Stat(filepath.Join(above, repository)); err == nil {
			return running.Shown([]string{filepath.Base(above)}, longestProject)
		}
		if above == filepath.Dir(above) {
			return running.Shown([]string{filepath.Base(folder)}, longestProject)
		}
	}
}
