//go:build darwin || linux

package tools

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/account"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	loginTimeout = 5 * time.Second
	pipeGrace    = 200 * time.Millisecond
	outputLimit  = 1 << 20
	mark         = "tsynapse-asks-for-the-path"
	question     = "echo " + mark + "; /usr/bin/env; echo " + mark
)

func askLoginShell(ctx context.Context) []string {
	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()
	return askShell(ctx, account.Shell(ctx))
}

func askShell(ctx context.Context, shell string) []string {
	if shell == "" {
		return nil
	}
	output := &printed.Whole{Limit: outputLimit}
	command := exec.CommandContext(ctx, shell)
	command.Args = append(command.Args, "-l", "-i", "-c", question)
	command.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "TSYN_") })
	command.Stdout = output
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = pipeGrace
	_ = command.Run()
	return absolute(pathIn(output.String()))
}

func pathIn(output string) string {
	_, answer, _ := strings.Cut(output, mark+"\n")
	answer, _, complete := strings.Cut(answer, "\n"+mark)
	if !complete {
		return ""
	}
	for line := range strings.Lines(answer) {
		if path, found := strings.CutPrefix(line, "PATH="); found {
			return path
		}
	}
	return ""
}
