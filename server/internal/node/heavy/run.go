package heavy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/running"
)

const (
	insideVariable = "TSYN_HEAVY_TURN"
	longestShown   = 120
)

var ErrNoCommand = errors.New("name the command: tsyn heavy -- make test")

func (q *Queue) Run(ctx context.Context, sessionID string, arguments []string, streams running.Streams) (err error) {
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
	return running.Shown(arguments, longestShown)
}

func run(ctx context.Context, arguments []string, streams running.Streams) error {
	return running.Run(ctx, arguments, []string{insideVariable + "=1"}, streams)
}
