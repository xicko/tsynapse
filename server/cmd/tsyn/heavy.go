package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/node/heavy"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/running"
)

const tryLater = 75

const heavyDescription = `Usage: tsyn heavy [--alone] -- command...

Runs a command that keeps many processors busy, such as a build or a whole test
suite, when it is its turn. Such commands run one after the other on this
computer, so that it stays usable. It prints what the command prints and ends with
its exit code. It needs neither the hub nor the node.

  tsyn heavy -- make test
  tsyn heavy --alone -- ./measure.sh

`

func runHeavy(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	var work heavy.Work
	options := newOptions("heavy", os.Stderr)
	options.Usage = func() {
		_, _ = io.WriteString(os.Stderr, heavyDescription)
		options.PrintDefaults()
	}
	options.BoolVar(&work.Alone, "alone", false, "run no other heavy command beside this one, for a measurement")
	if err := options.Parse(arguments); err != nil {
		return err
	}
	folder := configFolder()
	places, err := heavyPlaces(filepath.Join(folder, installedName))
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "tsynapse: Heavy commands run one at a time, because the settings cannot be read:", err)
	}
	work.SessionID = processes.OwnMark()
	return heavy.In(folder, places).Run(ctx, work, options.Args(), running.Streams{Input: input, Output: output, Errors: os.Stderr})
}

func heavyPlaces(settingsFile string) (int, error) {
	values, err := config.ReadFile(settingsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return 1, nil
	}
	if err != nil {
		return 1, err
	}
	settings, err := config.LoadNodeFrom(values)
	if err != nil {
		return 1, err
	}
	return int(settings.HeavyPlaces), nil
}

func exitCode(err error) (code int, isSaid bool) {
	if ended, ok := errors.AsType[running.EndedError](err); ok {
		return ended.Code, true
	}
	if errors.Is(err, install.ErrAtWork) {
		return tryLater, false
	}
	return 1, false
}
