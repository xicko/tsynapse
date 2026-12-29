package adb

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const pipeGrace = 10 * time.Second

func (e *Executor) execute(ctx context.Context, serial string, timeout time.Duration, input string, arguments ...string) (nodelink.ADBResult, error) {
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	program, err := e.Program(limited)
	if err != nil {
		return nodelink.ADBResult{}, err
	}
	output := &cappedOutput{}
	environment, release, err := e.environmentFor(limited, serial)
	if err != nil {
		return nodelink.ADBResult{}, err
	}
	defer release()
	command := newCommand(limited, environment, program, toPhone(serial, arguments))
	command.Stdout = output
	command.Stderr = output
	if input != "" {
		command.Stdin = strings.NewReader(input)
	}

	err = printed.Ended(command.Run())
	timedOut := false
	var exited *exec.ExitError
	switch {
	case err == nil:
	case ctx.Err() != nil:
		return nodelink.ADBResult{}, ctx.Err()
	case limited.Err() != nil:
		timedOut = true
	case errors.As(err, &exited):
	default:
		return nodelink.ADBResult{}, fmt.Errorf("run adb: %w", err)
	}
	text, truncated := output.text()
	return nodelink.ADBResult{ExitCode: command.ProcessState.ExitCode(), Output: text, Truncated: truncated, TimedOut: timedOut}, nil
}

func newCommand(ctx context.Context, environment []string, path string, arguments []string) *exec.Cmd {
	command := exec.CommandContext(ctx, path)
	command.Env = environment
	command.Args = append(command.Args, arguments...)
	command.WaitDelay = pipeGrace
	processes.EndTogether(command)
	return command
}
