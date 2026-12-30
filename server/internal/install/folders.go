package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	atHome          = "~/"
	agentFolderMode = 0o755
)

func (c Computer) makeAgentFolders(roots string) error {
	for wanted := range strings.SplitSeq(roots, ",") {
		inside, isAtHome := strings.CutPrefix(strings.TrimSpace(wanted), atHome)
		if !isAtHome || inside == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(c.home, inside)); err == nil {
			continue
		}
		if err := makeInside(c.home, inside); err != nil {
			return fmt.Errorf("make the folder %s for agents: %w", wanted, err)
		}
	}
	return nil
}

func makeInside(home, inside string) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return root.MkdirAll(filepath.Clean(inside), agentFolderMode)
}
