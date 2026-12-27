package running

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	endPatience = 10 * time.Second
	signalBase  = 128
)

type EndedError struct{ Code int }

func (e EndedError) Error() string { return fmt.Sprintf("the command ended with %d", e.Code) }

func (e EndedError) WasInterrupted() bool { return e.Code == signalBase+int(syscall.SIGINT) }

type Streams struct {
	Input  io.Reader
	Output io.Writer
	Errors io.Writer
}

func Run(ctx context.Context, arguments, environment []string, streams Streams, began func(id int)) error {
	command, err := find(ctx, arguments, environment)
	if err != nil {
		return err
	}
	command.Stdin, command.Stdout, command.Stderr = streams.Input, streams.Output, streams.Errors
	if err := command.Start(); err != nil {
		return resultOf(err)
	}
	if began != nil {
		began(command.Process.Pid)
	}
	return resultOf(command.Wait())
}

func find(ctx context.Context, arguments, environment []string) (*exec.Cmd, error) {
	program, err := exec.LookPath(arguments[0])
	if err != nil {
		return nil, fmt.Errorf("start the command: %w", err)
	}
	return prepare(ctx, program, arguments[1:], environment), nil
}

func prepare(ctx context.Context, program string, arguments, environment []string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	command.Env = append(os.Environ(), environment...)
	command.Cancel = func() error {
		processes.EndWithChildren(context.WithoutCancel(ctx), command.Process.Pid, endPatience)
		return nil
	}
	command.WaitDelay = endPatience
	return command
}

func resultOf(err error) error {
	ended, isEnd := errors.AsType[*exec.ExitError](err)
	switch {
	case err == nil, errors.Is(err, exec.ErrWaitDelay):
		return nil
	case !isEnd:
		return fmt.Errorf("run the command: %w", err)
	}
	if status, isKnown := ended.Sys().(syscall.WaitStatus); isKnown && status.Signaled() {
		return EndedError{Code: signalBase + int(status.Signal())}
	}
	return EndedError{Code: max(1, ended.ExitCode())}
}

func Shown(arguments []string, longest int) string {
	return inOneLine(strings.Join(arguments, " "), longest)
}

func inOneLine(text string, longest int) string {
	text = strings.Map(func(letter rune) rune {
		if unicode.IsSpace(letter) {
			return ' '
		}
		if !unicode.IsPrint(letter) {
			return -1
		}
		return letter
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if letters := []rune(text); len(letters) > longest {
		return string(letters[:longest-1]) + "…"
	}
	return text
}
