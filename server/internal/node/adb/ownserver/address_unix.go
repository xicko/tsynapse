//go:build unix

package ownserver

import (
	"os"
	"path/filepath"
)

const (
	longestSocketPath = 100

	ownerOnly = 0o700
	othersMay = 0o077
)

func chooseAddress(folder, name string) (address, error) {
	path := filepath.Join(folder, name+".sock")
	if folder != "" && len(path) <= longestSocketPath && isPrivate(folder) {
		return address{network: socketFile, path: path}, nil
	}
	temporary, err := os.MkdirTemp("", "tsyn-")
	if err != nil {
		return address{}, err
	}
	return address{network: socketFile, path: filepath.Join(temporary, name+".sock"), folder: temporary}, nil
}

func isPrivate(folder string) bool {
	if err := os.MkdirAll(folder, ownerOnly); err != nil {
		return false
	}
	information, err := os.Stat(folder)
	return err == nil && information.Mode().Perm()&othersMay == 0
}
