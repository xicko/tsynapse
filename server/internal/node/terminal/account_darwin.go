package terminal

import (
	"context"
	"os/exec"
	"strings"
)

func accountShell(ctx context.Context) string {
	entry, err := exec.CommandContext(ctx, "/usr/bin/id", "-P").Output()
	if err != nil {
		return ""
	}
	details := strings.TrimSpace(string(entry))
	return details[strings.LastIndexByte(details, ':')+1:]
}
