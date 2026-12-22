package terminal

import (
	"context"
	"errors"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Executor struct {
	settings config.Node
	logger   *slog.Logger
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{settings: settings, logger: logger}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityTerminal
}

func (e *Executor) Available(context.Context) error {
	return errors.New("not implemented yet")
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return nil
}

func (e *Executor) Run(context.Context, node.Caller) error {
	return nil
}
