package wake

import (
	"context"
	"log/slog"
	"net"
	"runtime"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Executor struct {
	system string
	look   func(ctx context.Context) (survey, error)
	open   func(ctx context.Context, target outlet) (net.Conn, error)
	logger *slog.Logger
}

func New(_ config.Node, logger *slog.Logger) *Executor {
	return &Executor{system: runtime.GOOS, look: look, open: openBroadcast, logger: logger}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityWake
}

func (e *Executor) Available(context.Context) error {
	_, err := systemInterfaces()
	return err
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodWakeSend: e.send}
}
