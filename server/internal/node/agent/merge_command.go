package agent

import (
	"os"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/projects"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const scriptLimit = 500

func mergeCommandIn(directory string, number int64) *nodelink.AgentMergeCommand {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	project, isRead := projects.ReadManifest(root)
	script := strings.TrimSpace(project.Scripts["merge"])
	if !isRead || script == "" {
		return nil
	}
	runner := project.Runner(root)
	line := runner + " run merge "
	if runner == projects.DefaultRunner {
		line += "-- "
	}
	return &nodelink.AgentMergeCommand{Line: line + strconv.FormatInt(number, 10), Script: shorten.Bytes(script, scriptLimit), Directory: directory}
}
