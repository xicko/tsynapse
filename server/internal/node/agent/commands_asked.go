package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeShell      = "Bash"
	longestToldLine  = 4 << 10
	repositoryFolder = ".git"
)

var plainShellFields = []string{"command", "description", "timeout", "run_in_background"}

type plainCommand struct {
	line   string
	folder string
}

type workingCopy struct {
	top        string
	main       string
	repository string
}

func plainClaudeCommand(request permissionRequest, fields []field) plainCommand {
	line, count := "", 0
	for _, field := range fields {
		if !slices.Contains(plainShellFields, field.name) {
			return plainCommand{}
		}
		if field.name == "command" {
			line, count = field.value, count+1
		}
	}
	if request.Tool != claudeShell || count != 1 {
		return plainCommand{}
	}
	return plainCommand{line: line, folder: request.Folder}
}

func (e *Executor) workingCopyOf(ctx context.Context, directory string) workingCopy {
	program, err := e.git(ctx)
	if err != nil {
		return workingCopy{}
	}
	home, err := program.Home(ctx, directory)
	switch {
	case errors.Is(err, git.ErrNoRepository) && !holdsRepositories(ctx, directory):
		return workingCopy{top: directory, main: directory}
	case err != nil:
		return workingCopy{}
	}
	top, topErr := filepath.EvalSymlinks(home.Top)
	main, mainErr := filepath.EvalSymlinks(home.Main)
	if topErr != nil || mainErr != nil || liesInAnother(e.allowed(), top, main) {
		return workingCopy{}
	}
	return workingCopy{top: top, main: main, repository: home.Remote}
}

func liesInAnother(roots []string, top, main string) bool {
	for above := filepath.Dir(top); isAllowed(roots, above); above = filepath.Dir(above) {
		if _, err := os.Lstat(filepath.Join(above, repositoryFolder)); err == nil && above != main {
			return true
		}
		if above == filepath.Dir(above) {
			break
		}
	}
	return false
}

func (w workingCopy) tells(asked plainCommand) *nodelink.AgentShellCommand {
	if w.top == "" || asked.line == "" || len(asked.line) > longestToldLine || asked.folder == "" {
		return nil
	}
	folder, err := filepath.EvalSymlinks(asked.folder)
	if err != nil {
		return nil
	}
	inside, err := filepath.Rel(w.top, folder)
	if err != nil || !filepath.IsLocal(inside) || !utf8.ValidString(folder) {
		return nil
	}
	return &nodelink.AgentShellCommand{Line: asked.line, Repository: w.repository, Main: w.main, Folder: filepath.ToSlash(inside)}
}
