package account

import (
	"context"
	"os/exec"
	"strings"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func Shell(ctx context.Context) string {
	entry, err := printed.Answer(exec.CommandContext(ctx, "/usr/bin/id", "-P"))
	if err != nil {
		return ""
	}
	details := strings.TrimSpace(string(entry))
	return details[strings.LastIndexByte(details, ':')+1:]
}
