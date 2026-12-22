package agent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const homePrefix = "~/"

func openRoots(configured []string) ([]string, error) {
	var roots []string
	for _, entry := range configured {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if rest, relative := strings.CutPrefix(entry, homePrefix); relative {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("find the home folder: %w", err)
			}
			entry = filepath.Join(home, rest)
		}
		root, err := realDirectory(entry)
		if err != nil {
			return nil, fmt.Errorf("TSYN_AGENT_ROOTS: %w", err)
		}
		if !slices.Contains(roots, root) {
			roots = append(roots, root)
		}
	}
	if len(roots) == 0 {
		return nil, errors.New("set TSYN_AGENT_ROOTS to the folders where agents may work")
	}
	return roots, nil
}

func realDirectory(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%s is not an absolute path", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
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

func allowedDirectory(roots []string, directory string) (string, error) {
	resolved, err := realDirectory(directory)
	if err != nil {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "%s", err)
	}
	if !slices.ContainsFunc(roots, func(root string) bool { return contains(root, resolved) }) {
		return "", nodelink.Errorf(nodelink.CodeForbidden, "%s is outside the folders where agents may work", directory)
	}
	return resolved, nil
}

func contains(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
