package terminal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
)

func findShell(_ context.Context, configured string) (string, error) {
	if configured != "" {
		path, err := exec.LookPath(configured)
		if err != nil {
			return "", fmt.Errorf("TSYN_NODE_SHELL: %w", err)
		}
		return path, nil
	}
	for _, candidate := range []string{"pwsh.exe", "powershell.exe", os.Getenv("COMSPEC"), "cmd.exe"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", errors.New("no shell was found, set TSYN_NODE_SHELL")
}

func loginArguments(shell string) []string {
	return []string{shell}
}

func environment(inherited []string, _ *user.User, _, _ string) []string {
	return withoutNodeSettings(inherited)
}

func forScreens(inherited []string) []string {
	return append(withoutNodeSettings(inherited), "TERM=xterm-256color")
}
