package power

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func runProgram(ctx context.Context, program string, arguments ...string) (string, error) {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	output, err := printed.Words(command)
	text := strings.TrimSpace(output)
	if err != nil {
		return text, fmt.Errorf("%w: %s", err, text)
	}
	return text, nil
}
