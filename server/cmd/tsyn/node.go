package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/node/camera"
	"github.com/xicko/tsynapse/server/internal/node/notifications"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/node/update"
)

const logSetting = "TSYN_LOG_FILE"

type nodeStart struct {
	settingsFile string
	isTrial      bool
	input        io.Reader
	output       io.Writer
}

func runNode(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	options := newOptions("node", output)
	started := nodeStart{input: input, output: output}
	options.StringVar(&started.settingsFile, "settings", "", "read the settings from this `file` and not from the environment")
	options.BoolVar(&started.isTrial, strings.TrimLeft(update.TrialOption, "-"), false, "used by an update: prove to the node that started this one that it works")
	if err := parse(options, arguments); err != nil {
		return err
	}
	if started.settingsFile == "" {
		settings, err := config.LoadNode()
		if err != nil {
			return err
		}
		return started.link(ctx, settings, newLogger(settings.LogLevel, os.Stderr))
	}
	values, err := config.ReadFile(started.settingsFile)
	if err != nil {
		return err
	}
	return started.linkWith(ctx, values)
}

func (s nodeStart) linkWith(ctx context.Context, values map[string]string) error {
	path := values[logSetting]
	if path == "" {
		return s.linkLoggingTo(ctx, values, func(level slog.Level) *slog.Logger { return newLogger(level, os.Stderr) })
	}
	log, err := logfile.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	loggerFor := func(level slog.Level) *slog.Logger { return slog.New(install.NewProgressHandler(log, level)) }
	err = s.linkLoggingTo(ctx, values, loggerFor)
	if err == nil || s.isTrial {
		return err
	}
	loggerFor(slog.LevelError).Error(install.MessageStopped, "reason", err)
	return fmt.Errorf("the node stopped. %s says why", path)
}

func (s nodeStart) linkLoggingTo(ctx context.Context, values map[string]string, loggerFor func(slog.Level) *slog.Logger) error {
	settings, err := config.LoadNodeFrom(values)
	if err != nil {
		return err
	}
	if settings.SearchPath != "" {
		if err := os.Setenv("PATH", settings.SearchPath); err != nil {
			return fmt.Errorf("TSYN_NODE_PATH: %w", err)
		}
	}
	return s.link(ctx, settings, loggerFor(settings.LogLevel))
}

func (s nodeStart) link(ctx context.Context, settings config.Node, logger *slog.Logger) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	tools.LogTo(logger)
	settings.StateDir = configFolder()
	settings.Release = thisProgram.release
	for _, name := range settings.UnknownCapabilities() {
		logger.Warn("TSYN_NODE_CAPABILITIES names something that does not exist, so nothing is on for it", "name", name, "known", config.Capabilities())
	}
	care, err := s.caretaker(settings, logger)
	if err != nil {
		return err
	}
	here := &computer{settings: settings, output: s.helperOutput(), logger: logger, care: care, app: camera.NewApp(logger), changed: make(chan struct{}, 1)}
	self := seat.Holder{Kind: seat.KindService, Hub: settings.HubURL}
	if settings.StopWithInput {
		self.Kind = seat.KindApp
		go func() {
			defer stop()
			here.follow(s.input)
		}()
	}
	if apprentice, isTried := care.(*update.Apprentice); isTried {
		go func() {
			defer stop()
			apprentice.Listen(s.input)
		}()
	}
	for {
		place := seat.New(configFolder(), self, logger)
		if notifications.OnlyTheAppReads {
			place.Beside(here.sendBeside)
		}
		if err := place.Run(ctx, here.run); err != nil {
			return err
		}
		next, canChange := care.(successor)
		if !canChange || !next.IsReady() || ctx.Err() != nil || next.Try(ctx) {
			return nil
		}
	}
}
