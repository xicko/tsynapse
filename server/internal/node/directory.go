package node

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const homePrefix = "~/"

type folderError struct {
	error
	path string
}

func (e folderError) WithoutPath() string {
	return strings.ReplaceAll(e.Error(), e.path, "…")
}

func ConfiguredDirectory(path string) (string, error) {
	path = strings.TrimSpace(path)
	if rest, relative := strings.CutPrefix(path, homePrefix); relative {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the home folder: %w", err)
		}
		path = filepath.Join(home, rest)
	}
	return RealDirectory(path)
}

func RealDirectory(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", folderError{error: fmt.Errorf("this is not an absolute path: %s", path), path: path}
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", folderError{error: fmt.Errorf("there is no folder %s", path), path: path}
	}
	if err != nil {
		return "", folderError{error: fmt.Errorf("%s cannot be opened", path), path: path}
	}
	details, err := os.Stat(resolved)
	if err != nil {
		return "", folderError{error: fmt.Errorf("%s cannot be opened", path), path: path}
	}
	if !details.IsDir() {
		return "", folderError{error: fmt.Errorf("%s is not a folder", path), path: path}
	}
	return resolved, nil
}
