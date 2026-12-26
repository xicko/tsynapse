package heavy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/running"
)

const (
	insideVariable = "TSYN_HEAVY_TURN"
	longestShown   = 120
)

var ErrNoCommand = errors.New("name the command: tsyn heavy -- make test")

func (q *Queue) Run(ctx context.Context, work Work, arguments []string, streams running.Streams) (err error) {
	if len(arguments) == 0 {
		return ErrNoCommand
	}
	if os.Getenv(insideVariable) != "" {
		if work.Alone {
			say(streams.Errors, "--alone changes nothing here, because this command is part of one that has its turn already. Put it on the outer command.")
		}
		return run(ctx, arguments, streams)
	}
	began := time.Now()
	hasWaited := false
	work.Command = Shown(arguments)
	turn, err := q.Wait(ctx, work, func(line Line) {
		hasWaited = true
		say(streams.Errors, waitingWords(line))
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
		say(streams.Errors, "It starts now, after "+clock.Since(began).Round(time.Second).String()+".")
	}
	return run(ctx, arguments, streams)
}

func say(output io.Writer, words string) {
	_, _ = fmt.Fprintln(output, "tsynapse: "+words)
}

func waitingWords(line Line) string {
	words := "Heavy work takes turns on this computer, so this one waits. "
	if count := len(line.Running); count > 0 {
		running := make([]string, 0, count)
		for _, one := range line.Running {
			running = append(running, one.Command+" (since "+one.Began.Local().Format("15:04")+")")
		}
		words += counted(count, "runs", "run") + " now: " + strings.Join(running, ", ") + ". "
	}
	if count := len(line.Before); count > 0 {
		return words + counted(count, "waits", "wait") + " before this one."
	}
	return words + "This one is next."
}

func counted(count int, one, several string) string {
	if count == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", count, several)
}

func Shown(arguments []string) string {
	return running.Shown(arguments, longestShown)
}

func run(ctx context.Context, arguments []string, streams running.Streams) error {
	return running.Run(ctx, arguments, []string{insideVariable + "=1"}, streams)
}
