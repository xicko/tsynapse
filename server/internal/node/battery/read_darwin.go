package battery

import (
	"context"
	"fmt"
	"os/exec"
)

func readBattery(ctx context.Context) (reading, error) {
	output, err := exec.CommandContext(ctx, "/usr/bin/pmset", "-g", "batt").Output()
	if err != nil {
		return reading{}, fmt.Errorf("run pmset: %w", err)
	}
	return parsePmset(string(output))
}
