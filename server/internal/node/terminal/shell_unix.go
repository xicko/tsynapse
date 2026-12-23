//go:build darwin || linux

package terminal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/account"
)

const lookupTimeout = 5 * time.Second

func findShell(ctx context.Context, configured string) (string, error) {
	if configured != "" {
		path, err := exec.LookPath(configured)
		if err != nil {
			return "", fmt.Errorf("TSYN_NODE_SHELL: %w", err)
		}
		return path, nil
	}
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	for _, candidate := range []string{account.Shell(ctx), os.Getenv("SHELL"), "/bin/sh"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", errors.New("no shell was found, set TSYN_NODE_SHELL")
}

func loginArguments(shell string) []string {
	return []string{"-" + filepath.Base(shell)}
}

func environment(inherited []string, owner *user.User, shell, directory string) []string {
	return append(forScreens(inherited),
		"HOME="+owner.HomeDir,
		"USER="+owner.Username,
		"LOGNAME="+owner.Username,
		"SHELL="+shell,
		"PWD="+directory,
	)
}

func forScreens(inherited []string) []string {
	variables := withoutNodeSettings(inherited)
	if !choosesCharacters(variables) {
		variables = append(variables, "LANG="+defaultLanguage())
	}
	return append(variables, "TERM=xterm-256color", "COLORTERM=truecolor")
}

func choosesCharacters(variables []string) bool {
	return slices.ContainsFunc(variables, func(entry string) bool {
		name, value, _ := strings.Cut(entry, "=")
		return value != "" && (name == "LANG" || name == "LC_ALL" || name == "LC_CTYPE")
	})
}

func defaultLanguage() string {
	if runtime.GOOS == "darwin" {
		return "en_US.UTF-8"
	}
	return "C.UTF-8"
}
