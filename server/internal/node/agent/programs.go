package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/node/tools"
)

var errNotInstalled = errors.New("the program was not found")

func installFolders(home, system string) []string {
	if !filepath.IsAbs(home) {
		return nil
	}
	places := []string{".npm-global/bin", ".claude/local", ".nvm/versions/node/*/bin"}
	switch system {
	case "windows":
		places = []string{"AppData/Roaming/npm", "AppData/Local/pnpm", "scoop/shims", "AppData/Roaming/nvm/*", ".claude/local"}
	case "darwin":
		places = append(places, "Library/pnpm", "Library/Application Support/fnm/node-versions/*/installation/bin")
	default:
		places = append(places, ".local/share/pnpm", ".local/share/fnm/node-versions/*/installation/bin")
	}
	var folders []string
	for _, place := range places {
		matches, err := filepath.Glob(filepath.Join(home, filepath.FromSlash(place)))
		if err == nil {
			folders = append(folders, matches...)
		}
	}
	return folders
}

func programNames(name, system string) []string {
	if system == "windows" {
		return []string{name + ".exe", name + ".cmd"}
	}
	return []string{name}
}

func (e *Executor) findProgram(ctx context.Context, name string) (string, error) {
	if chosen := e.chosen[name]; chosen != "" {
		return chosenProgram(name, chosen)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return e.newest(ctx, tools.FindAll(ctx, programNames(name, runtime.GOOS), installFolders(home, runtime.GOOS)))
}

func chosenProgram(name, path string) (string, error) {
	setting := "TSYN_" + strings.ToUpper(name) + "_PATH"
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%s is not a full path", setting)
	}
	program, err := exec.LookPath(path)
	if err != nil {
		return "", fmt.Errorf("%s names a program that cannot be started", setting)
	}
	return program, nil
}

func (e *Executor) newest(ctx context.Context, programs []string) (string, error) {
	switch len(programs) {
	case 0:
		return "", errNotInstalled
	case 1:
		return programs[0], nil
	}
	versions := make([]string, len(programs))
	var group sync.WaitGroup
	for index, program := range programs {
		group.Go(func() { versions[index], _ = e.versions.of(ctx, program) })
	}
	group.Wait()
	best := 0
	for index, version := range versions {
		if compareVersions(version, versions[best]) > 0 {
			best = index
		}
	}
	return programs[best], nil
}

var passedVariables = []string{
	"HOME", "USER", "LOGNAME", "SHELL", "LANG", "TZ", "TERM", "TMPDIR",
	"CLAUDE_CONFIG_DIR", "CODEX_HOME",
	"USERPROFILE", "USERNAME", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA", "PROGRAMDATA", "PROGRAMFILES",
	"SYSTEMROOT", "SYSTEMDRIVE", "WINDIR", "COMSPEC", "PATHEXT", "TEMP", "TMP",
}

var passedPrefixes = []string{"LC_", "XDG_"}

func environment(inherited []string, program string) []string {
	var passed []string
	search := ""
	for _, entry := range inherited {
		name, value, _ := strings.Cut(entry, "=")
		upper := strings.ToUpper(name)
		switch {
		case upper == "PATH":
			search = value
		case slices.Contains(passedVariables, upper), hasPassedPrefix(upper):
			passed = append(passed, entry)
		}
	}
	return append(passed, "PATH="+searchPath(search, program))
}

func hasPassedPrefix(name string) bool {
	return slices.ContainsFunc(passedPrefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}

func searchPath(inherited, program string) string {
	directories := filepath.SplitList(inherited)
	for _, directory := range append([]string{filepath.Dir(program)}, tools.Folders()...) {
		if !slices.Contains(directories, directory) {
			directories = append(directories, directory)
		}
	}
	return strings.Join(directories, string(os.PathListSeparator))
}
