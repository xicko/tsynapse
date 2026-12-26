package agent

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func openRoots(configured []string) (roots, missing []string, err error) {
	var failures []error
	for _, entry := range configured {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		root, err := node.ConfiguredDirectory(entry)
		if err != nil {
			missing = append(missing, strings.TrimSpace(entry))
			failures = append(failures, fmt.Errorf("TSYN_AGENT_ROOTS: %w", err))
			continue
		}
		if !slices.Contains(roots, root) {
			roots = append(roots, root)
		}
	}
	switch {
	case len(roots) > 0:
		return roots, missing, nil
	case len(failures) > 0:
		return nil, missing, errors.Join(failures...)
	default:
		return nil, nil, errors.New("set TSYN_AGENT_ROOTS to the folders where agents may work")
	}
}

func allowedDirectory(roots []string, directory string) (string, error) {
	resolved, err := node.RealDirectory(directory)
	if err != nil {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "%s", err)
	}
	if !isAllowed(roots, resolved) {
		return "", nodelink.Errorf(nodelink.CodeForbidden, "%s is outside the folders where agents may work", directory)
	}
	return resolved, nil
}

func (e *Executor) openDirectory(wanted string) (string, error) {
	if directory, isOwn := e.questions.holds(wanted); isOwn {
		return directory, nil
	}
	_, _ = e.openFolders()
	return allowedDirectory(e.allowed(), wanted)
}

func isAllowed(roots []string, directory string) bool {
	return slices.ContainsFunc(roots, func(root string) bool { return contains(root, directory) })
}

func contains(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
