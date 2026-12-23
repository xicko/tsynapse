package files

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookInterval = 5 * time.Minute
	callTimeout  = 15 * time.Second
)

type Executor struct {
	settings   config.Node
	logger     *slog.Logger
	patience   patience
	reception  *reception
	deliveries *deliveries
	look       chan struct{}
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{
		settings: settings,
		logger:   logger.With("capability", nodelink.CapabilityFiles),
		patience: usualPatience,
		look:     make(chan struct{}, 1),
	}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityFiles
}

func (e *Executor) Available(context.Context) error {
	received, err := openFolder(e.settings.ReceiveDir)
	if err != nil {
		return err
	}
	requests, err := node.NewHubRequests(e.settings)
	if err != nil {
		return err
	}
	e.reception = &reception{
		folder:   received,
		tailnet:  node.NewTailnet(e.settings),
		port:     e.settings.ReceivePort,
		stored:   newLedger(),
		patience: e.patience,
		logger:   e.logger,
		arrivals: map[string]*arrival{},
	}
	e.deliveries = &deliveries{
		reception: e.reception,
		content:   requests,
		silent:    e.patience.silent,
		setbacks:  map[string]setback{},
		logger:    e.logger,
	}
	return nil
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodFilesExpect: e.expect,
		nodelink.MethodFilesLook:   e.lookNow,
	}
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	for {
		e.deliveries.collect(ctx, hub)
		select {
		case <-ctx.Done():
			return nil
		case <-e.look:
		case <-ticker.C:
		}
	}
}

func (e *Executor) Close() {
	e.reception.close()
	e.deliveries.close()
}

func (e *Executor) expect(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.FileExpect
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, errInvalidRequest
	}
	expected, err := e.reception.expect(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("expect a file: %w", err)
	}
	return expected, nil
}

func (e *Executor) lookNow(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
	select {
	case e.look <- struct{}{}:
	default:
	}
	return struct{}{}, nil
}
