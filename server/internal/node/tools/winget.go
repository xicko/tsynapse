package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

func FindWinget(ctx context.Context) (string, error) {
	if path, err := Find(ctx, "winget"); err == nil {
		return path, nil
	}
	return exec.LookPath(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe"))
}
