package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/node/seat"
)

const logSetting = "TSYN_LOG_FILE"

func runNode(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	options := newOptions("node", output)
	path := options.String("settings", "", "read the settings from this `file` and not from the environment")
	if err := parse(options, arguments); err != nil {
		return err
	}
	if *path == "" {
		settings, err := config.LoadNode()
		if err != nil {
			return err
		}
		return link(ctx, settings, input, output, newLogger(settings.LogLevel, os.Stderr))
	}
	values, err := config.ReadFile(*path)
	if err != nil {
		return err
	}
	return linkWith(ctx, values, input, output)
}

func linkWith(ctx context.Context, values map[string]string, input io.Reader, output io.Writer) error {
	path := values[logSetting]
	if path == "" {
		return linkLoggingTo(ctx, values, input, output, func(level slog.Level) *slog.Logger { return newLogger(level, os.Stderr) })
	}
	log, err := logfile.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	loggerFor := func(level slog.Level) *slog.Logger { return slog.New(install.NewProgressHandler(log, level)) }
	if err := linkLoggingTo(ctx, values, input, output, loggerFor); err != nil {
		loggerFor(slog.LevelError).Error(install.MessageStopped, "reason", err.Error())
		return fmt.Errorf("the node stopped. %s says why", path)
	}
	return nil
}

func linkLoggingTo(ctx context.Context, values map[string]string, input io.Reader, output io.Writer, loggerFor func(slog.Level) *slog.Logger) error {
	settings, err := config.LoadNodeFrom(values)
	if err != nil {
		return err
	}
	if settings.SearchPath != "" {
		if err := os.Setenv("PATH", settings.SearchPath); err != nil {
			return fmt.Errorf("TSYN_NODE_PATH: %w", err)
		}
	}
	return link(ctx, settings, input, output, loggerFor(settings.LogLevel))
}

func link(ctx context.Context, settings config.Node, input io.Reader, output io.Writer, logger *slog.Logger) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	settings.StateDir = configFolder()
	here := &computer{settings: settings, output: output, logger: logger}
	self := seat.Holder{Kind: seat.KindService, Hub: settings.HubURL}
	if settings.StopWithInput {
		self.Kind = seat.KindApp
		go func() {
			defer stop()
			here.follow(input)
		}()
	}
	return seat.New(configFolder(), self, logger).Run(ctx, here.run)
}
