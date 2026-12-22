package main

import (
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
)

func executors(config.Node, *slog.Logger) []node.Executor {
	return nil
}
