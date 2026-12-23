package terminal

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const forgottenAfter = 10 * time.Minute

type Executor struct {
	settings config.Node
	logger   *slog.Logger
	kind     kind
	limits   limits
	usage    usage

	mutex  sync.Mutex
	closed bool
	kept   map[string]*session
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	created := &Executor{settings: settings, logger: logger, limits: defaultLimits, kept: map[string]*session{}}
	created.kind = created.shells()
	return created
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityTerminal
}

func (e *Executor) Available(ctx context.Context) error {
	if err := supported(); err != nil {
		return err
	}
	_, err := findShell(ctx, e.settings.Shell)
	return err
}

func (e *Executor) Busy() string {
	if e.usage.isWithin(forgottenAfter) {
		return e.kind.busy
	}
	return ""
}

func (e *Executor) Holds() string {
	if e.usage.isOpen() {
		return e.kind.held
	}
	return ""
}

func (e *Executor) Handlers(hub node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		e.kind.open: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.open(ctx, hub, body, stream)
		},
		e.kind.join: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.join(ctx, hub, body, stream)
		},
		e.kind.close: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return nil, e.close(ctx, hub, body)
		},
		nodelink.MethodTerminalFolders: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return completeFolder(ctx, body)
		},
	}
}

func (e *Executor) open(ctx context.Context, hub node.Caller, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.TerminalOpen
	if err := json.Unmarshal(body, &request); err != nil || request.KeepAs != "" && uuid.Validate(request.KeepAs) != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the terminal request is not valid")
	}
	if request.Columns == 0 || request.Rows == 0 {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "a terminal needs at least one column and one row")
	}
	plan, err := e.kind.prepare(ctx, request)
	if err != nil {
		return nil, err
	}
	console, err := start(plan, size{columns: request.Columns, rows: request.Rows})
	if err != nil {
		plan.end()
		e.logger.Error("start a shell", "error", err)
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the shell could not be started")
	}
	opened := newSession(request.KeepAs, node.HubOf(hub), console, &e.usage, e.logger)
	opened.program = plan.program
	go func() {
		defer plan.end()
		opened.live()
	}()
	if !opened.isKept() {
		return serveOnce(ctx, opened, stream)
	}
	if err := e.keep(ctx, opened); err != nil {
		opened.end(err)
		<-opened.over
		return nil, err
	}
	return opened.serve(ctx, stream, 0, false)
}

func serveOnce(ctx context.Context, opened *session, stream *nodelink.Stream) (any, error) {
	exit, err := opened.serve(ctx, stream, 0, true)
	if err != nil {
		opened.end(err)
	}
	<-opened.over
	return exit, err
}

func (e *Executor) join(ctx context.Context, hub node.Caller, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.TerminalJoin
	if err := json.Unmarshal(body, &request); err != nil || request.After < 0 {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the terminal request is not valid")
	}
	found := e.find(hub, request.TerminalID)
	if found == nil {
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the terminal is not open on this computer")
	}
	return found.serve(ctx, stream, request.After, request.Watched)
}

func (e *Executor) close(ctx context.Context, hub node.Caller, body json.RawMessage) error {
	var request nodelink.TerminalClose
	if err := json.Unmarshal(body, &request); err != nil {
		return nodelink.Errorf(nodelink.CodeInvalid, "the terminal request is not valid")
	}
	closing := e.find(hub, request.TerminalID)
	if closing == nil {
		return nil
	}
	go e.end(errClosed, closing)
	select {
	case <-closing.forgotten:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
