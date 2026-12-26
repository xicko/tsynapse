//go:build unix

package ownserver

import (
	"os"
	"path/filepath"
)

const longestSocketPath = 100

func chooseAddress(folder, name string) (address, error) {
	path := filepath.Join(folder, name+".sock")
	if folder != "" && len(path) <= longestSocketPath {
		return address{network: socketFile, path: path}, os.MkdirAll(folder, 0o700)
	}
	temporary, err := os.MkdirTemp("", "tsyn-")
	if err != nil {
		return address{}, err
	}
	return address{network: socketFile, path: filepath.Join(temporary, name+".sock"), folder: temporary}, nil
}
