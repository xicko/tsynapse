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
		return "", fmt.Errorf("this is not an absolute path: %s", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("there is no folder %s", path)
	}
	if err != nil {
		return "", fmt.Errorf("%s cannot be opened", path)
	}
	details, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("%s cannot be opened", path)
	}
	if !details.IsDir() {
		return "", fmt.Errorf("%s is not a folder", path)
	}
	return resolved, nil
}
