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

func (c Computer) makeFolders(options Options) error {
	for wanted := range strings.SplitSeq(options.AgentRoots+","+options.ReceiveDir, ",") {
		inside, isInside := c.insideHome(strings.TrimSpace(wanted))
		if !isInside {
			continue
		}
		if _, err := os.Stat(filepath.Join(c.home, inside)); err == nil {
			continue
		}
		if err := makeInside(c.home, inside); err != nil {
			return fmt.Errorf("make the folder %s: %w", wanted, err)
		}
	}
	return nil
}

func (c Computer) insideHome(folder string) (inside string, isInside bool) {
	inside, isShort := strings.CutPrefix(folder, atHome)
	if !isShort {
		from, err := filepath.Rel(c.home, folder)
		if err != nil {
			return "", false
		}
		inside = from
	}
	inside = filepath.Clean(inside)
	return inside, inside != "." && filepath.IsLocal(inside)
}

func makeInside(home, inside string) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return root.MkdirAll(inside, agentFolderMode)
}
