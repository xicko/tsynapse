package wake

import (
	"context"
	"os"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func readSettings(_ context.Context, wired *card) []nodelink.WakeCheck {
	return linuxChecks(os.DirFS("/sys/class/net"), wired)
}
