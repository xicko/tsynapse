package wake

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Executor struct {
	routes func() ([]route, error)
	logger *slog.Logger
}

func New(_ config.Node, logger *slog.Logger) *Executor {
	return &Executor{routes: systemRoutes, logger: logger}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityWake
}

func (e *Executor) Available(context.Context) error {
	_, err := e.routes()
	return err
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodWakeSend: e.send}
}

func (e *Executor) Run(context.Context, node.Caller) error {
	return nil
}

func (e *Executor) send(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.WakeSend
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the wake request is not valid")
	}
	packet, err := magicPacket(request.MACAddress)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "%v", err)
	}
	routes, err := e.routes()
	if err != nil {
		return nil, err
	}
	sent := false
	for _, target := range routes {
		if err := sendPacket(ctx, target, packet); err != nil {
			e.logger.Warn("send a wake-on-LAN packet", "destination", target.destination, "error", err)
			continue
		}
		sent = true
	}
	if !sent {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "no network could carry the wake-on-LAN packet")
	}
	return struct{}{}, nil
}
