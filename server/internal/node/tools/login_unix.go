//go:build darwin || linux

package tools

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/account"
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
	shell := account.Shell(ctx)
	if shell == "" {
		shell = os.Getenv("SHELL")
	}
	return askShell(ctx, shell)
}

func askShell(ctx context.Context, shell string) []string {
	if shell == "" {
		return nil
	}
	output := &limitedOutput{}
	command := exec.CommandContext(ctx, shell)
	command.Args = append(command.Args, "-l", "-i", "-c", question)
	command.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "TSYN_") })
	command.Stdout = output
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = pipeGrace
	_ = command.Run()
	return absolute(pathIn(output.text.String()))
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

type limitedOutput struct {
	text bytes.Buffer
}

func (o *limitedOutput) Write(data []byte) (int, error) {
	if o.text.Len()+len(data) > outputLimit {
		return 0, errors.New("the shell prints too much")
	}
	return o.text.Write(data)
}
