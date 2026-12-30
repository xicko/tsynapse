package onlookers

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func thisScreen(*slog.Logger) source { return linux{list: listOnLinux} }

func listOnLinux(ctx context.Context) ([]connection, error) {
	listed, err := printed.Answer(exec.CommandContext(ctx, "ss", "-tnHOi", "state", "established", "( sport = :3389 or ( sport >= :5900 and sport <= :5999 ) )"))
	if err != nil {
		return nil, fmt.Errorf("list the connections with ss: %w", err)
	}
	return connectionsOfLinux(string(listed)), nil
}
