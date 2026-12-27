package comeback

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

func mayStart(Thing) bool { return true }

func startService(ctx context.Context, one Thing) error {
	start := exec.CommandContext(ctx, launchctl, "kickstart")
	start.Args = append(start.Args, fmt.Sprintf("gui/%d/%s", os.Getuid(), one.Name))
	if err := start.Run(); err != nil {
		return fmt.Errorf("start a service: %w", err)
	}
	return nil
}
