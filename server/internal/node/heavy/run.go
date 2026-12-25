package heavy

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
)

const (
	insideVariable = "TSYN_HEAVY_TURN"
	longestShown   = 120
)

var ErrNoCommand = errors.New("name the command: tsyn heavy -- make test")

type Ended struct{ Code int }

func (e Ended) Error() string { return fmt.Sprintf("the command ended with %d", e.Code) }

type Streams struct {
	Input  io.Reader
	Output io.Writer
	Errors io.Writer
}

func (q *Queue) Run(ctx context.Context, sessionID string, arguments []string, streams Streams) (err error) {
	if len(arguments) == 0 {
		return ErrNoCommand
	}
	if os.Getenv(insideVariable) != "" {
		return run(ctx, arguments, streams)
	}
	began := time.Now()
	hasWaited := false
	turn, err := q.Wait(ctx, Work{SessionID: sessionID, Command: Shown(arguments)}, func(ahead []Work) {
		hasWaited = true
		say(streams.Errors, waitingWords(ahead))
	})
	if ctx.Err() != nil {
		return fmt.Errorf("wait for the turn: %w", err)
	}
	if err != nil {
		say(streams.Errors, "The queue for heavy work cannot be used, so this starts without it: "+err.Error())
		return run(ctx, arguments, streams)
	}
	defer func() { err = errors.Join(err, turn.End()) }()
	if hasWaited {
		say(streams.Errors, "It starts now, after "+time.Since(began).Round(time.Second).String()+".")
	}
	return run(ctx, arguments, streams)
}

func say(output io.Writer, words string) {
	_, _ = fmt.Fprintln(output, "tsynapse: "+words)
}

func waitingWords(ahead []Work) string {
	words := "This computer does one heavy thing at a time, so this one waits. Now: " + ahead[0].Command
	if ahead[0].Runs() {
		words += ", since " + ahead[0].Began.Local().Format("15:04")
	}
	if more := len(ahead) - 1; more > 0 {
		words += fmt.Sprintf(". Before this one: %d more", more)
	}
	return words + "."
}

func Shown(arguments []string) string {
	words := strings.Map(func(letter rune) rune {
		if unicode.IsSpace(letter) {
			return ' '
		}
		if !unicode.IsPrint(letter) {
			return -1
		}
		return letter
	}, strings.Join(arguments, " "))
	words = strings.Join(strings.Fields(words), " ")
	if letters := []rune(words); len(letters) > longestShown {
		return string(letters[:longestShown-1]) + "…"
	}
	return words
}

func run(ctx context.Context, arguments []string, streams Streams) error {
	program, err := exec.LookPath(arguments[0])
	if err != nil {
		return fmt.Errorf("start the command: %w", err)
	}
	err = prepare(ctx, program, arguments[1:], streams).Run()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		return Ended{Code: max(1, ended.ExitCode())}
	}
	if err != nil {
		return fmt.Errorf("run the command: %w", err)
	}
	return nil
}

func prepare(ctx context.Context, program string, arguments []string, streams Streams) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	command.Env = append(os.Environ(), insideVariable+"=1")
	command.Stdin, command.Stdout, command.Stderr = streams.Input, streams.Output, streams.Errors
	command.Cancel = func() error {
		if err := command.Process.Signal(syscall.SIGTERM); err != nil {
			return command.Process.Kill()
		}
		return nil
	}
	command.WaitDelay = endPatience
	return command
}
