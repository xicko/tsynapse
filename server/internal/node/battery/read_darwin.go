package battery

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func readBattery(ctx context.Context) (reading, error) {
	output, err := printed.Answer(exec.CommandContext(ctx, "/usr/bin/pmset", "-g", "batt"))
	if err != nil {
		return reading{}, fmt.Errorf("run pmset: %w", err)
	}
	return parsePmset(string(output))
}
