package files

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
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
	output     io.Writer
	logger     *slog.Logger
	patience   patience
	reception  *reception
	deliveries *deliveries
	reporter   *reporter
	lanes      []*lane
	arriving   atomic.Int64
	archive    string
	carrier    Carrier
	onward     atomic.Pointer[onward]
}

func New(settings config.Node, output io.Writer, logger *slog.Logger) *Executor {
	if !settings.StopWithInput {
		output = nil
	}
	return &Executor{
		settings: settings,
		output:   output,
		logger:   logger.With("capability", nodelink.CapabilityFiles),
		patience: usualPatience,
		lanes:    newLanes(smallFile),
		carrier:  nobody{},
	}
}

func (e *Executor) CarryWith(carrier Carrier) {
	e.carrier = carrier
}

func (e *Executor) Folder() (path string, isOpen bool) {
	if passes := e.onward.Load(); passes != nil {
		return passes.ledger.folder.path, true
	}
	return "", false
}

func (e *Executor) Wish(senderID string, keys []string, to nodelink.ExplorerSpot) {
	if passes := e.onward.Load(); passes != nil {
		passes.wish(senderID, keys, to)
	}
}

func (e *Executor) Resume() {
	if passes := e.onward.Load(); passes != nil {
		passes.resume()
	}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityFiles
}

func (e *Executor) Available(context.Context) error {
	received, err := openFolder(e.settings.ReceiveDir, partSuffix)
	if err != nil {
		return err
	}
	received.arriving = &e.arriving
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
	announcer := newAnnouncer(e.output, received.path, e.logger)
	passes := newOnward(kept, announcer, e.carrier, e.logger)
	e.reporter = &reporter{ledger: kept, news: newBell(), logger: e.logger}
	life, stop := context.WithCancel(context.Background())
	e.reception = &reception{
		life:      life,
		stop:      stop,
		folder:    received,
		tailnet:   node.NewTailnet(e.settings),
		port:      e.settings.ReceivePort,
		ledger:    kept,
		reporter:  e.reporter,
		announcer: announcer,
		onward:    passes,
		patience:  e.patience,
		logger:    e.logger,
		arrivals:  map[string]*arrival{},
	}
	e.deliveries = &deliveries{
		puller:    puller{ledger: kept, content: requests, silent: e.patience.silent, logger: e.logger},
		reception: e.reception,
		onward:    passes,
		setbacks:  map[string]setback{},
	}
	e.onward.Store(passes)
	passes.resume()
	return nil
}

func (e *Executor) Busy() string {
	if e.arriving.Load() > 0 {
		return "a file arrives"
	}
	return ""
}

func (e *Executor) Holds() string {
	if e.reception != nil && e.reception.isExpecting() {
		return "a file is on its way"
	}
	return e.Busy()
}

func (e *Executor) Work(node.Asker) []node.Work {
	if what := e.Holds(); what != "" {
		return []node.Work{{What: fmt.Sprintf("%s. It continues afterwards", what)}}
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
	return archiveCalled(arrivals)
}

func (e *Executor) SwitchedOff() {
	path, err := e.archivePath()
	if err == nil {
		err = forgetEverything(path, e.logger)
	}
	if err != nil {
		e.logger.Warn("forget the files that came and the unfinished ones", "error", err)
	}
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	var group sync.WaitGroup
	for _, own := range e.lanes {
		group.Go(func() { e.deliveries.work(ctx, hub, own) })
	}
	group.Go(func() { e.reporter.work(ctx, hub) })
	group.Wait()
	return nil
}

func (e *Executor) Close() {
	e.onward.Store(nil)
	e.reception.close()
	e.reception.onward.close()
	e.reception.announcer.close()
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
		own.look.ring()
	}
	return struct{}{}, nil
}
