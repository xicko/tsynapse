package main

import (
	"io"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/agent"
	"github.com/xicko/tsynapse/server/internal/node/battery"
	"github.com/xicko/tsynapse/server/internal/node/camera"
	"github.com/xicko/tsynapse/server/internal/node/copies"
	"github.com/xicko/tsynapse/server/internal/node/explorer"
	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/folders"
	"github.com/xicko/tsynapse/server/internal/node/notifications"
	"github.com/xicko/tsynapse/server/internal/node/power"
	"github.com/xicko/tsynapse/server/internal/node/screen"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/node/wake"
)

func executors(settings config.Node, app *camera.App, output io.Writer, logger *slog.Logger) []node.Executor {
	phones := adb.New(settings, logger)
	phones.ShowLiveIn(
		terminal.ForPhones(logger, phones.LiveView),
		screen.New(settings.StateDir, phones.Program, phones.HoldCable, logger),
	)
	received, browsed := files.New(settings, output, logger), explorer.New(settings, logger)
	received.CarryWith(browsed)
	browsed.TakeFrom(received)
	return []node.Executor{
		battery.New(settings, logger),
		wake.New(settings, logger),
		power.New(logger),
		phones,
		terminal.New(settings, logger),
		agent.New(settings, logger),
		received,
		folders.New(settings, logger),
		browsed,
		notifications.New(settings, logger),
		copies.New(settings, copies.Folder, logger),
		camera.New(app, logger),
	}
}
