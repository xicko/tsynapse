package wake

import (
	"context"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func readSettings(ctx context.Context, _ *card) []nodelink.WakeCheck {
	settings, err := exec.CommandContext(ctx, "/usr/bin/pmset", "-g", "custom").Output()
	if err != nil {
		return macChecks("")
	}
	return macChecks(string(settings))
}
