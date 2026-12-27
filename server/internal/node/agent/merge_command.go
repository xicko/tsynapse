package agent

import (
	"encoding/json"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	manifestName  = "package.json"
	manifestLimit = 1 << 20
	scriptLimit   = 500

	defaultRunner = "npm"
)

var (
	runners  = []string{"pnpm", "yarn", "bun", defaultRunner}
	lockedBy = []struct{ file, runner string }{{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"bun.lock", "bun"}, {"bun.lockb", "bun"}}
)

type manifest struct {
	PackageManager string            `json:"packageManager"`
	Scripts        map[string]string `json:"scripts"`
}

func mergeCommandIn(directory string, number int64) *nodelink.AgentMergeCommand {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	project, isRead := readManifest(root)
	script := strings.TrimSpace(project.Scripts["merge"])
	if !isRead || script == "" {
		return nil
	}
	runner := runnerOf(root, project)
	line := runner + " run merge "
	if runner == defaultRunner {
		line += "-- "
	}
	return &nodelink.AgentMergeCommand{Line: line + strconv.FormatInt(number, 10), Script: cut(script, scriptLimit), Directory: directory}
}

func readManifest(root *os.Root) (project manifest, isRead bool) {
	file, err := root.Open(manifestName)
	if err != nil {
		return project, false
	}
	defer func() { _ = file.Close() }()
	if details, err := file.Stat(); err != nil || !details.Mode().IsRegular() {
		return project, false
	}
	return project, json.NewDecoder(io.LimitReader(file, manifestLimit)).Decode(&project) == nil
}

func runnerOf(root *os.Root, project manifest) string {
	if named, _, _ := strings.Cut(project.PackageManager, "@"); slices.Contains(runners, named) {
		return named
	}
	for _, lock := range lockedBy {
		if _, err := root.Lstat(lock.file); err == nil {
			return lock.runner
		}
	}
	return defaultRunner
}
