package adb

import (
	"context"
	"os/exec"
	"strconv"
	"time"
)

const taskkillTimeout = 5 * time.Second

func killWithChildren(command *exec.Cmd) {
	command.Cancel = func() error {
		ctx, cancel := context.WithTimeout(context.Background(), taskkillTimeout)
		defer cancel()
		process := strconv.Itoa(command.Process.Pid)
		if err := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", process).Run(); err != nil {
			return command.Process.Kill()
		}
		return nil
	}
}
