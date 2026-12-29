package wake

import (
	"context"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

func readSettings(ctx context.Context, _ *card) []nodelink.WakeCheck {
	settings, err := printed.Answer(exec.CommandContext(ctx, "/usr/bin/pmset", "-g", "custom"))
	if err != nil {
		return macChecks("")
	}
	return macChecks(string(settings))
}
