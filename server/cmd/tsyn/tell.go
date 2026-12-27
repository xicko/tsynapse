package main

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/running"
	"github.com/xicko/tsynapse/server/internal/node/tell"
)

const tellDescription = `Usage: tsyn tell [options] command...

Runs a command and sends one message to your devices when it has ended: whether
it went well, how long it took and the last line that it wrote. Phones stay
silent while you work at a computer that shows the message, too. The exit code
is the one of the command. After Ctrl+C nothing is sent.

  tsyn tell pnpm build
  tsyn tell --quiet ./sync-photos.sh

`

func runTell(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	options := newOptions("tell", os.Stderr)
	hub := options.String("hub", "", hubOption)
	isQuiet := options.Bool("quiet", false, "leave the last line of the command out of the message")
	options.Usage = func() {
		_, _ = io.WriteString(os.Stderr, tellDescription)
		options.PrintDefaults()
	}
	if err := options.Parse(arguments); err != nil {
		return err
	}
	if options.NArg() == 0 {
		options.Usage()
		return errors.New("name the command: tsyn tell pnpm build")
	}
	settings, err := sendSettings(*hub)
	if err != nil {
		return err
	}
	listener, err := tell.NewHub(settings, func(cause error) { say("%v. Trying again", cause) })
	if err != nil {
		return err
	}
	finished := tell.Finished{Command: tell.CommandOf(options.Args())}
	streams := running.Streams{Input: input, Output: output, Errors: os.Stderr}
	began := time.Now()
	var result error
	if *isQuiet {
		result = running.Run(ctx, options.Args(), nil, streams, nil)
	} else {
		finished.LastLine, result = running.Remembering(ctx, options.Args(), streams, tell.LongestLine)
	}
	finished.Took = clock.AwakeSince(began)
	ended, isEnd := errors.AsType[running.EndedError](result)
	if ctx.Err() != nil || ended.WasInterrupted() || result != nil && !isEnd {
		return result
	}
	finished.Code = ended.Code
	if err := listener.Tell(ctx, finished); err != nil {
		say("no message was sent: %v", err)
	}
	return result
}
