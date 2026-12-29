package machine

import (
	"context"
	"os/exec"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

func Read(ctx context.Context) nodelink.Machine {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	found := nodelink.Machine{Kind: nodelink.KindUnknown, System: "macOS"}
	if version, err := unix.Sysctl("kern.osproductversion"); err == nil {
		found.System += " " + version
	}
	if name, err := printed.Answer(exec.CommandContext(ctx, "/usr/sbin/scutil", "--get", "ComputerName")); err == nil {
		found.ChosenName = strings.TrimSpace(string(name))
	}
	hardware, err := printed.Answer(exec.CommandContext(ctx, "/usr/sbin/system_profiler", "-json", "-detailLevel", "mini", "SPHardwareDataType"))
	if err == nil {
		if kind, model, err := parseHardware(hardware); err == nil {
			found.Kind, found.Model = kind, model
		}
	}
	if found.Model == "" {
		found.Model, _ = unix.Sysctl("hw.model")
	}
	return found
}
