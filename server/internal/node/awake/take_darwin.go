package awake

import (
	"context"
	"os"
	"os/exec"
	"strconv"
)

func take(ctx context.Context) (Hold, error) {
	return startChild(caffeinate(ctx, os.Getpid()), func() {})
}

func caffeinate(ctx context.Context, node int) *exec.Cmd {
	command := exec.CommandContext(ctx, "/usr/bin/caffeinate")
	command.Args = append(command.Args, "-i", "-w", strconv.Itoa(node))
	return command
}
