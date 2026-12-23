package adb

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const pipeGrace = time.Second

func (e *Executor) execute(ctx context.Context, timeout time.Duration, input string, arguments ...string) (nodelink.ADBResult, error) {
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	program, err := e.program(limited)
	if err != nil {
		return nodelink.ADBResult{}, err
	}
	output := &cappedOutput{}
	command := newCommand(limited, program, arguments)
	command.Stdout = output
	command.Stderr = output
	if input != "" {
		command.Stdin = strings.NewReader(input)
	}

	err = command.Run()
	var exited *exec.ExitError
	switch {
	case err == nil, errors.Is(err, exec.ErrWaitDelay):
	case ctx.Err() != nil:
		return nodelink.ADBResult{}, ctx.Err()
	case limited.Err() != nil:
		return nodelink.ADBResult{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb did not finish within %s", timeout)
	case errors.As(err, &exited):
	default:
		return nodelink.ADBResult{}, fmt.Errorf("run adb: %w", err)
	}
	text, truncated := output.text()
	return nodelink.ADBResult{ExitCode: command.ProcessState.ExitCode(), Output: text, Truncated: truncated}, nil
}

func newCommand(ctx context.Context, path string, arguments []string) *exec.Cmd {
	command := exec.CommandContext(ctx, path)
	command.Args = append(command.Args, arguments...)
	command.WaitDelay = pipeGrace
	killWithChildren(command)
	return command
}
