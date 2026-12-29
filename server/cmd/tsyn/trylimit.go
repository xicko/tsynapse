package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/throttle"
	"github.com/xicko/tsynapse/server/internal/node/throttle/trial"
)

const (
	limitsOfALoad    = "100,75,50,25,0,50"
	limitOfACommand  = "50"
	shortestTryLimit = time.Second

	tryLimitDescription = `Usage: tsyn try-limit [options] [-- command...]

Shows how well the limit for agents works on this computer. It keeps all
processors busy for about half a minute, limits that load to one share after the
other and prints what it really took. With a command it limits that command until
it ends.

  tsyn try-limit
  tsyn try-limit --limits 25 -- make test

`
)

var errLimits = errors.New("the limits are numbers from 0 to 100 with commas between them, for example 75,50,25")

func runTryLimit(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("try-limit", output)
	options.Usage = func() {
		_, _ = io.WriteString(output, tryLimitDescription)
		options.PrintDefaults()
	}
	limits := options.String("limits", "", "the limits in `percent`, one after the other (default "+limitsOfALoad+", for a command "+limitOfACommand+")")
	length := options.Duration("each", 5*time.Second, "how `long` each limit is measured")
	inTurns := options.Bool("turns", false, "stop and continue the load in short turns, as on a Mac, also where the system has something better")
	if err := options.Parse(arguments); err != nil {
		return err
	}
	if *limits == "" {
		*limits = limitsOfALoad
		if options.NArg() > 0 {
			*limits = limitOfACommand
		}
	}
	wanted, err := parseLimits(*limits)
	if err != nil {
		return err
	}
	program, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find this program: %w", err)
	}
	return trial.Run(ctx, trial.Plan{
		Program: program, Limits: wanted, Length: max(shortestTryLimit, *length), InTurns: *inTurns, Command: options.Args(),
		Output: output, Messages: os.Stderr, Logger: newLogger(slog.LevelWarn, os.Stderr),
	})
}

func parseLimits(text string) ([]int, error) {
	var limits []int
	for part := range strings.SplitSeq(text, ",") {
		percent, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || percent < throttle.Paused || percent > throttle.Unlimited {
			return nil, errLimits
		}
		limits = append(limits, percent)
	}
	return limits, nil
}

func runTryLimitLoad(ctx context.Context, arguments []string, _ io.Reader, _ io.Writer) error {
	return trial.Load(ctx, arguments)
}
