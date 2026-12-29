package power

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func runProgram(ctx context.Context, program string, arguments ...string) error {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	if output, err := printed.Words(command); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(output))
	}
	return nil
}
