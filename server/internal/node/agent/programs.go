package agent

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/tools"
)

func findProgram(ctx context.Context, name string) (string, error) {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return tools.Find(ctx, name)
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
