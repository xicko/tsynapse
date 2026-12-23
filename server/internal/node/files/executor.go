package files

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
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
	lanes      []*lane
	archive    string
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{
		settings: settings,
		logger:   logger.With("capability", nodelink.CapabilityFiles),
		patience: usualPatience,
		lanes:    newLanes(smallFile),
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
	saved := e.openArchive()
	kept, err := openLedger(received, saved, e.logger)
	if err != nil {
		saved.close()
		return err
	}
	life, stop := context.WithCancel(context.Background())
	e.reception = &reception{
		life:     life,
		stop:     stop,
		folder:   received,
		tailnet:  node.NewTailnet(e.settings),
		port:     e.settings.ReceivePort,
		ledger:   kept,
		patience: e.patience,
		logger:   e.logger,
		arrivals: map[string]*arrival{},
	}
	e.deliveries = &deliveries{
		reception: e.reception,
		ledger:    kept,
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

func (e *Executor) openArchive() archive {
	path, err := e.archivePath()
	if err == nil {
		var opened archive
		if opened, err = openArchive(path); err == nil {
			return opened
		}
	}
	e.logger.Warn("unfinished files start again after a restart", "error", err)
	return archive{}
}

func (e *Executor) archivePath() (string, error) {
	if e.archive != "" {
		return e.archive, nil
	}
	return usualArchive()
}

func (e *Executor) SwitchedOff() {
	path, err := e.archivePath()
	if err == nil {
		err = discardUnfinished(path, e.logger)
	}
	if err != nil {
		e.logger.Warn("remove the unfinished files", "error", err)
	}
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	var group sync.WaitGroup
	for _, own := range e.lanes {
		group.Go(func() { e.deliveries.work(ctx, hub, own) })
	}
	group.Wait()
	return nil
}

func (e *Executor) Close() {
	e.reception.close()
	e.reception.ledger.archive.close()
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
	for _, own := range e.lanes {
		own.nudge()
	}
	return struct{}{}, nil
}
