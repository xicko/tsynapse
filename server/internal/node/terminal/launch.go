package terminal

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type size struct {
	columns uint16
	rows    uint16
}

type launch struct {
	path        string
	arguments   []string
	directory   string
	environment []string
	program     string
	ended       func()
}

func (l launch) end() {
	if l.ended != nil {
		l.ended()
	}
}

func (e *Executor) prepareShell(ctx context.Context, request nodelink.TerminalOpen) (launch, error) {
	account, err := user.Current()
	if err != nil {
		return launch{}, fmt.Errorf("find the account of this node: %w", err)
	}
	directory, err := findDirectory(account.HomeDir, request.Directory)
	if err != nil {
		return launch{}, err
	}
	shell, err := findShell(ctx, e.settings.Shell)
	if err != nil {
		return launch{}, nodelink.Errorf(nodelink.CodeUnavailable, "this computer has no usable shell")
	}
	plan := launch{
		path:        shell,
		arguments:   loginArguments(shell),
		directory:   directory,
		environment: environment(os.Environ(), account, shell, directory),
	}
	if len(request.Command) > 0 {
		plan.arguments = request.Command
		plan.path, err = tools.FindTyped(ctx, request.Command[0])
		if err != nil {
			return launch{}, nodelink.Errorf(nodelink.CodeNotFound, "the command does not exist on this computer")
		}
	}
	return plan, nil
}

func findDirectory(home, requested string) (string, error) {
	if requested == "" && !isDirectory(home) {
		return string(filepath.Separator), nil
	}
	directory := requested
	if rest, found := strings.CutPrefix(requested, "~"); found && (rest == "" || os.IsPathSeparator(rest[0])) {
		directory = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(directory) {
		directory = filepath.Join(home, directory)
	}
	if !isDirectory(directory) {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "the directory does not exist on this computer")
	}
	return directory, nil
}

func isDirectory(path string) bool {
	details, err := os.Stat(path)
	return err == nil && details.IsDir()
}

func withoutNodeSettings(inherited []string) []string {
	kept := make([]string, 0, len(inherited))
	for _, entry := range inherited {
		if !strings.HasPrefix(strings.ToUpper(entry), "TSYN_") {
			kept = append(kept, entry)
		}
	}
	return kept
}
