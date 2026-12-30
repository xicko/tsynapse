package onlookers

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func thisScreen(*slog.Logger) source { return linux{list: listOnLinux} }

func listPrograms(ctx context.Context) ([]program, error) {
	ids, err := process.PidsWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the programs: %w", err)
	}
	listed := make([]program, 0, len(ids))
	for _, id := range ids {
		name, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", id))
		if err != nil {
			continue
		}
		listed = append(listed, program{id: id, name: strings.TrimSpace(string(name))})
	}
	return listed, nil
}

func listOnLinux(ctx context.Context) ([]connection, error) {
	listed, err := printed.Answer(exec.CommandContext(ctx, "ss", "-tnHOi", "state", "established", "( sport = :3389 or ( sport >= :5900 and sport <= :5999 ) )"))
	if err != nil {
		return nil, fmt.Errorf("list the connections with ss: %w", err)
	}
	return connectionsOfLinux(string(listed)), nil
}
