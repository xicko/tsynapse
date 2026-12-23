//go:build !darwin && !windows

package awake

import (
	"fmt"
	"os/exec"
)

func take() (Hold, error) {
	command := exec.Command("systemd-inhibit", "--what=idle", "--who=tsynapse", "--why=An agent or a terminal is in use", "cat")
	input, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("prepare systemd-inhibit: %w", err)
	}
	return startChild(command, func() { _ = input.Close() })
}
