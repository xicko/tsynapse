package processes

import (
	"context"
	"os/exec"
	"strconv"
	"time"
)

const taskkillTimeout = 5 * time.Second

func EndTogether(command *exec.Cmd) {
	command.Cancel = func() error {
		ctx, cancel := context.WithTimeout(context.Background(), taskkillTimeout)
		defer cancel()
		kill := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID")
		kill.Args = append(kill.Args, strconv.Itoa(command.Process.Pid))
		if err := kill.Run(); err != nil {
			return command.Process.Kill()
		}
		return nil
	}
}
