//go:build unix

package screen

import (
	"os"
	"path/filepath"
)

const (
	socketFileName    = "screen.sock"
	longestSocketPath = 100
)

func chooseAddress(folder string) (address, error) {
	path := filepath.Join(folder, socketFileName)
	if folder != "" && len(path) <= longestSocketPath {
		return address{network: socketFile, path: path}, os.MkdirAll(folder, 0o700)
	}
	temporary, err := os.MkdirTemp("", "tsyn-")
	if err != nil {
		return address{}, err
	}
	return address{network: socketFile, path: filepath.Join(temporary, socketFileName), folder: temporary}, nil
}
