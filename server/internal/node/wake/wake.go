package wake

import (
	"context"
	"log/slog"
	"net"
	"net/netip"
	"runtime"
	"sync/atomic"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Executor struct {
	system string
	look   func(ctx context.Context) (survey, error)
	read   func(ctx context.Context, wired *card) []nodelink.WakeCheck
	open   func(ctx context.Context, target outlet) (net.Conn, error)
	pathTo func(ctx context.Context, address netip.Addr) (directPath, error)
	logger *slog.Logger

	isRefused atomic.Bool
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	client := &local.Client{Socket: settings.TailscaleSocket, UseSocketOnly: settings.TailscaleSocket != ""}
	return &Executor{system: runtime.GOOS, look: look, read: readSettings, open: openBroadcast, pathTo: tailnet{client: client}.pathTo, logger: logger}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityWake
}

func (e *Executor) Available(context.Context) error {
	_, err := systemInterfaces()
	return err
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodWakeSend: e.send, nodelink.MethodWakeNeighbour: e.neighbour}
}
