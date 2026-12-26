package main

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/xicko/tsynapse/server/internal/node/heavy"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/running"
)

func runHeavy(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	options := newOptions("heavy -- command", os.Stderr)
	if err := options.Parse(arguments); err != nil {
		return err
	}
	return heavy.In(configFolder()).Run(ctx, processes.OwnMark(), options.Args(), running.Streams{Input: input, Output: output, Errors: os.Stderr})
}

func exitCode(err error) (code int, isSaid bool) {
	var ended running.Ended
	if errors.As(err, &ended) {
		return ended.Code, true
	}
	return 1, false
}
