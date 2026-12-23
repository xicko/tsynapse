//go:build !darwin && !windows

package machine

import (
	"context"
	"os"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func Read(context.Context) nodelink.Machine {
	return readLinux(os.DirFS("/"))
}
