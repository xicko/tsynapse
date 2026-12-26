package running

import (
	"context"
	"io"
)

func Remembering(ctx context.Context, arguments []string, streams Streams, longest int) (string, error) {
	command, err := prepare(ctx, arguments, nil)
	if err != nil {
		return "", err
	}
	last := &lastLine{}
	screen, isTerminal := screenOf(streams)
	if isTerminal {
		err = onScreen(command, screen, streams.Input, last)
	} else {
		command.Stdin = streams.Input
		command.Stdout, command.Stderr = io.MultiWriter(streams.Output, last), io.MultiWriter(streams.Errors, last)
		err = command.Run()
	}
	return last.shown(longest), resultOf(err)
}
