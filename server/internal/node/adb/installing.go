package adb

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/tools"
)

const winget = "winget"

type packageManager struct {
	program string
	command string
}

var packageManagers = map[string][]packageManager{
	"darwin": {{program: "brew", command: "brew install --cask android-platform-tools"}},
	"linux": {
		{program: "apt", command: "sudo apt install adb"},
		{program: "dnf", command: "sudo dnf install android-tools"},
		{program: "pacman", command: "sudo pacman -S android-tools"},
	},
	"windows": {{program: winget, command: "winget install Google.PlatformTools"}},
}

func howToInstall(system, wanted string, missing error, isInstalled func(program string) bool) error {
	if filepath.Base(wanted) == wanted {
		for _, manager := range packageManagers[system] {
			if isInstalled(manager.program) {
				return fmt.Errorf("%w. Install it with “%s”, or set TSYN_ADB_PATH", missing, manager.command)
			}
		}
	}
	return fmt.Errorf("%w. Install the Android platform tools, or set TSYN_ADB_PATH", missing)
}

func isFound(ctx context.Context) func(program string) bool {
	return func(program string) bool {
		if program == winget {
			_, err := tools.FindWinget(ctx)
			return err == nil
		}
		_, err := tools.Find(ctx, program)
		return err == nil
	}
}
