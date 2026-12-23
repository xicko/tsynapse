package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/node"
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
		return link(ctx, settings, input, newLogger(settings.LogLevel, os.Stderr))
	}
	values, err := config.ReadFile(*path)
	if err != nil {
		return err
	}
	return linkWith(ctx, values, input)
}

func linkWith(ctx context.Context, values map[string]string, input io.Reader) (err error) {
	target := io.Writer(os.Stderr)
	if values[logSetting] != "" {
		log, err := logfile.Open(values[logSetting])
		if err != nil {
			return err
		}
		defer func() { _ = log.Close() }()
		target = log
	}
	defer func() {
		if err != nil {
			newLogger(slog.LevelError, target).Error("the node stopped", "reason", err.Error())
		}
	}()
	settings, err := config.LoadNodeFrom(values)
	if err != nil {
		return err
	}
	if settings.SearchPath != "" {
		if err := os.Setenv("PATH", settings.SearchPath); err != nil {
			return fmt.Errorf("TSYN_NODE_PATH: %w", err)
		}
	}
	return link(ctx, settings, input, newLogger(settings.LogLevel, target))
}

func link(ctx context.Context, settings config.Node, input io.Reader, logger *slog.Logger) error {
	if settings.StopWithInput {
		var stop context.CancelFunc
		ctx, stop = context.WithCancel(ctx)
		defer stop()
		go func() {
			_, _ = io.Copy(io.Discard, input)
			stop()
		}()
	}
	running, err := node.New(ctx, settings, executors(settings, logger), logger)
	if err != nil {
		return err
	}
	return running.Run(ctx)
}
