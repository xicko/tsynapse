//go:build !darwin && !windows

package idle

import (
	"context"
	"os/exec"
	"regexp"
	"time"
)

const mutter = "org.gnome.Mutter.IdleMonitor"

var idleMilliseconds = regexp.MustCompile(`^t (\d+)`)

func read(ctx context.Context) (time.Duration, error) {
	command := exec.CommandContext(ctx, "busctl", "--user", "call", mutter, "/org/gnome/Mutter/IdleMonitor/Core", mutter, "GetIdletime")
	return ask(command, idleMilliseconds, time.Millisecond)
}
