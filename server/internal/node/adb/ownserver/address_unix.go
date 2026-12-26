//go:build unix

package ownserver

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	longestSocketPath = 100
	temporaryPrefix   = "tsyn-"

	ownerOnly = 0o700
	othersMay = 0o077
)

func chooseAddress(folder, name string) (address, error) {
	if fixed, fits := fixedIn(folder, name); fits && isPrivate(folder) {
		return fixed, nil
	}
	temporary, err := os.MkdirTemp("", temporaryPrefix)
	if err != nil {
		return address{}, err
	}
	return address{network: socketFile, path: socketIn(temporary, name), folder: temporary, note: noteIn(folder, name)}, nil
}

func leftovers(folder, name string) []address {
	var left []address
	if fixed, fits := fixedIn(folder, name); fits {
		left = append(left, fixed)
	}
	if kept, isOurs := keptIn(folder, name); isOurs {
		left = append(left, kept)
	}
	return left
}

func addressAt(path, name string) (address, bool) {
	folder := filepath.Dir(path)
	isOurs := path == socketIn(folder, name) && filepath.Dir(folder) == filepath.Clean(os.TempDir()) && strings.HasPrefix(filepath.Base(folder), temporaryPrefix)
	return address{network: socketFile, path: path, folder: folder}, isOurs
}

func fixedIn(folder, name string) (fixed address, fits bool) {
	path := socketIn(folder, name)
	return address{network: socketFile, path: path}, folder != "" && len(path) <= longestSocketPath
}

func socketIn(folder, name string) string {
	return filepath.Join(folder, name+".sock")
}

func isPrivate(folder string) bool {
	if err := os.MkdirAll(folder, ownerOnly); err != nil {
		return false
	}
	information, err := os.Stat(folder)
	return err == nil && information.Mode().Perm()&othersMay == 0
}
