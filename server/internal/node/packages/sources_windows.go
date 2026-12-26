package packages

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/tools"
)

func sources() []source {
	return []source{winget{program: findWinget, ask: ask}.source()}
}

func findWinget(ctx context.Context) (string, error) {
	if path, err := tools.Find(ctx, "winget"); err == nil {
		return path, nil
	}
	return exec.LookPath(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe"))
}
