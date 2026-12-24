//go:build !linux

package power

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func runProgram(ctx context.Context, program string, arguments ...string) (string, error) {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		return text, fmt.Errorf("%w: %s", err, text)
	}
	return text, nil
}
