package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	nodeProgram     = "node"
	packageFile     = "package.json"
	longestPackage  = 1 << 20
	longestFirst    = 256
	farthestPackage = 6
)

var atLeast = regexp.MustCompile(`^\s*>=?\s*v?(\d+(?:\.\d+){0,2})\s*$`)

func whyItStands(ctx context.Context, name, program string) string {
	if !startsWithNode(program) {
		return fmt.Sprintf("%s does not start on this computer. Run %s --version there to read why", name, name)
	}
	needed := neededNode(program)
	present, err := nodeFor(ctx, program)
	switch {
	case err != nil:
		return fmt.Sprintf("%s needs Node.js, which was not found on this computer. Install Node.js there", name)
	case needed != "" && compareVersions(whole(present), whole(needed)) < 0:
		return fmt.Sprintf("%s needs Node.js %s or newer, and this computer has %s. Update Node.js there", name, needed, present)
	default:
		return fmt.Sprintf("%s does not start on this computer. Run %s --version there to read why", name, name)
	}
}

func startsWithNode(program string) bool {
	file, err := os.Open(filepath.Clean(program))
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	first, _ := bufio.NewReader(io.LimitReader(file, longestFirst)).ReadBytes('\n')
	return bytes.HasPrefix(first, []byte("#!")) && bytes.Contains(first, []byte(nodeProgram))
}

func neededNode(program string) string {
	place, err := filepath.EvalSymlinks(program)
	if err != nil {
		return ""
	}
	for range farthestPackage {
		place = filepath.Dir(place)
		if needed, isPackage := engineOf(filepath.Join(place, packageFile)); isPackage {
			return needed
		}
	}
	return ""
}

func engineOf(path string) (needed string, isPackage bool) {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return "", false
	}
	defer func() { _ = file.Close() }()
	var described struct {
		Engines struct {
			Node string `json:"node"`
		} `json:"engines"`
	}
	if json.NewDecoder(io.LimitReader(file, longestPackage)).Decode(&described) != nil {
		return "", true
	}
	if found := atLeast.FindStringSubmatch(described.Engines.Node); found != nil {
		return found[1], true
	}
	return "", true
}

func nodeFor(ctx context.Context, program string) (string, error) {
	ctx, cancel := within(ctx, probeTimeout)
	defer cancel()
	known := environment(os.Environ(), program)
	command := exec.CommandContext(ctx, "/usr/bin/env", nodeProgram, "--version")
	command.Env, command.WaitDelay = known, outputGrace
	output, err := printed.Answer(command)
	if err != nil {
		return "", fmt.Errorf("ask Node.js for its version: %w", err)
	}
	return strings.TrimPrefix(strings.TrimSpace(string(output)), "v"), nil
}

func whole(version string) string {
	for strings.Count(version, ".") < 2 {
		version += ".0"
	}
	return version
}
