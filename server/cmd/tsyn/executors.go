package main

import (
	"io"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/agent"
	"github.com/xicko/tsynapse/server/internal/node/battery"
	"github.com/xicko/tsynapse/server/internal/node/copies"
	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/notifications"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/node/wake"
)

func executors(settings config.Node, output io.Writer, logger *slog.Logger) []node.Executor {
	return []node.Executor{
		battery.New(settings, logger),
		wake.New(settings, logger),
		adb.New(settings, logger),
		terminal.New(settings, logger),
		agent.New(settings, logger),
		files.New(settings, output, logger),
		notifications.New(settings, logger),
		copies.New(settings, copies.Folder, logger),
	}
}
