package tools

import (
	"context"
	"os/exec"
	"path/filepath"
)

const wingetName = "winget"

func FindWinget(ctx context.Context) (string, error) {
	return usual().findWinget(ctx)
}

func (f *finder) findWinget(ctx context.Context) (string, error) {
	if path, err := f.locate(ctx, wingetName); err == nil {
		return path, nil
	}
	aliases := filepath.Join(f.variable("LOCALAPPDATA"), "Microsoft", "WindowsApps")
	path, err := exec.LookPath(filepath.Join(aliases, wingetName+".exe"))
	if err != nil {
		f.tellMissing(wingetName, []string{aliases})
	}
	return path, err
}
