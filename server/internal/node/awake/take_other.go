//go:build !darwin && !windows

package awake

import (
	"context"
	"fmt"
	"os/exec"
)

func take(ctx context.Context) (Hold, error) {
	command := exec.CommandContext(ctx, "systemd-inhibit", "--what=idle", "--who=tsynapse", "--why=An agent works, a terminal is in use or a file arrives", "cat")
	input, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("prepare systemd-inhibit: %w", err)
	}
	return startChild(command, func() { _ = input.Close() })
}
