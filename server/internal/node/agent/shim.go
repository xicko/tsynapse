package agent

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const shimLimit = 64 << 10

var shimTargets = regexp.MustCompile(`"%(?:~dp0|dp0%)\\([^"%]+)"[ \t]+%\*`)

func shimTarget(script string) (string, bool) {
	found := shimTargets.FindAllStringSubmatch(script, -1)
	if len(found) == 0 {
		return "", false
	}
	return strings.ReplaceAll(found[len(found)-1][1], `\`, "/"), true
}

func behindShim(program string) (string, []string, error) {
	extension := strings.ToLower(filepath.Ext(program))
	if extension != ".cmd" && extension != ".bat" {
		return program, nil, nil
	}
	file, err := os.DirFS(filepath.Dir(program)).Open(filepath.Base(program))
	if err != nil {
		return "", nil, fmt.Errorf("read %s: %w", filepath.Base(program), err)
	}
	defer func() { _ = file.Close() }()
	script, err := io.ReadAll(io.LimitReader(file, shimLimit))
	if err != nil {
		return "", nil, fmt.Errorf("read %s: %w", filepath.Base(program), err)
	}
	relative, known := shimTarget(string(script))
	if !known {
		return "", nil, fmt.Errorf("%s does not name the program that it starts", filepath.Base(program))
	}
	folder := filepath.Dir(program)
	target := filepath.Join(folder, filepath.FromSlash(relative))
	switch strings.ToLower(filepath.Ext(target)) {
	case ".exe":
		return target, nil, nil
	case ".js", ".cjs", ".mjs":
		node, err := exec.LookPath(filepath.Join(folder, "node.exe"))
		if err != nil {
			node, err = exec.LookPath("node")
		}
		if err != nil {
			return "", nil, fmt.Errorf("find Node.js for %s: %w", filepath.Base(program), err)
		}
		return node, []string{target}, nil
	default:
		return "", nil, fmt.Errorf("%s starts something that is not a program", filepath.Base(program))
	}
}

func commandFor(ctx context.Context, program string, arguments []string) (*exec.Cmd, error) {
	started, leading, err := behindShim(program)
	if err != nil {
		return nil, err
	}
	return newCommand(ctx, started, slices.Concat(leading, arguments)), nil
}

func newCommand(ctx context.Context, program string, arguments []string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	return command
}
