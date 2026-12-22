package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

const versionTimeout = 5 * time.Second

var versionPattern = regexp.MustCompile(`\d+\.\d+\.\d+[0-9A-Za-z.+-]*`)

func findProgram(name string) (string, error) {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	for _, directory := range programDirectories() {
		if path, err := exec.LookPath(filepath.Join(directory, name)); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s is not installed", name)
}

func programDirectories() []string {
	directories := []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin"}
	if runtime.GOOS == "windows" {
		directories = nil
	}
	if home, err := os.UserHomeDir(); err == nil {
		directories = append([]string{filepath.Join(home, ".local", "bin"), filepath.Join(home, "bin")}, directories...)
	}
	return directories
}

func programVersion(ctx context.Context, program string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, program, "--version")
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = time.Second
	output, err := command.Output()
	if err != nil {
		return "", errors.New("the program did not tell its version")
	}
	version := versionPattern.FindString(string(output))
	if version == "" {
		return "", errors.New("the program did not tell its version")
	}
	return version, nil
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
	for _, directory := range append([]string{filepath.Dir(program)}, programDirectories()...) {
		if !slices.Contains(directories, directory) {
			directories = append(directories, directory)
		}
	}
	return strings.Join(directories, string(os.PathListSeparator))
}
