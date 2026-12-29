package agent

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	gitName        = "git"
	gitLifetime    = 10 * time.Minute
	appleGit       = "/usr/bin/git"
	appleSelector  = "/usr/bin/xcode-select"
	selectorAnswer = 3 * time.Second
)

func newGitFinder() *answers[string] {
	return newAnswers(func(_ string, failure error) time.Duration {
		if failure != nil {
			return versionLifetime
		}
		return gitLifetime
	})
}

func (e *Executor) git(ctx context.Context) (git.Program, error) {
	path, err := e.gits.get(ctx, gitName, e.locateGit)
	if err != nil {
		return git.Program{}, err
	}
	return git.New(path, environment(os.Environ(), path)), nil
}

func (e *Executor) findGit(ctx context.Context) (string, error) {
	names := []string{gitName}
	if runtime.GOOS == "windows" {
		names = []string{gitName + ".exe"}
	}
	var programs []string
	for _, path := range tools.FindAll(ctx, names, gitFolders(runtime.GOOS, os.Getenv)) {
		if runtime.GOOS == "darwin" && path == appleGit {
			path = behindAppleGit(ctx)
		}
		if path != "" {
			programs = append(programs, path)
		}
	}
	return e.newest(ctx, programs)
}

func gitFolders(system string, variable func(name string) string) []string {
	if system != "windows" {
		return nil
	}
	var folders []string
	for name, place := range map[string]string{"PROGRAMFILES": "Git/cmd", "LOCALAPPDATA": "Programs/Git/cmd"} {
		if base := variable(name); filepath.IsAbs(base) {
			folders = append(folders, filepath.Join(base, filepath.FromSlash(place)))
		}
	}
	return folders
}

func behindAppleGit(ctx context.Context) string {
	ctx, cancel := within(ctx, selectorAnswer)
	defer cancel()
	output, err := printed.Answer(exec.CommandContext(ctx, appleSelector, "-p"))
	if err != nil {
		return ""
	}
	path, err := exec.LookPath(filepath.Join(strings.TrimSpace(string(output)), "usr", "bin", gitName))
	if err != nil || !filepath.IsAbs(path) {
		return ""
	}
	return path
}
