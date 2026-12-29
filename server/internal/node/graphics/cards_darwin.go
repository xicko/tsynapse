package graphics

import (
	"context"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

func lookAtCards() func(ctx context.Context) []nodelink.GraphicsVitals {
	return func(ctx context.Context) []nodelink.GraphicsVitals {
		told, err := printed.Answer(exec.CommandContext(ctx, "/usr/sbin/ioreg", "-r", "-d", "1", "-w", "0", "-c", "IOAccelerator"))
		if err != nil {
			return nil
		}
		return readMacRegistry(string(told))
	}
}
