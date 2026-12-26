package power

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func runProgram(ctx context.Context, program string, arguments ...string) error {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
