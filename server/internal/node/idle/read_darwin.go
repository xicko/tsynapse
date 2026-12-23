package idle

import (
	"context"
	"os/exec"
	"regexp"
	"time"
)

var idleNanoseconds = regexp.MustCompile(`"HIDIdleTime" = (\d+)`)

func read(ctx context.Context) (time.Duration, error) {
	command := exec.CommandContext(ctx, "/usr/sbin/ioreg", "-r", "-d", "1", "-c", "IOHIDSystem", "-k", "HIDIdleTime")
	return ask(command, idleNanoseconds, time.Nanosecond)
}
