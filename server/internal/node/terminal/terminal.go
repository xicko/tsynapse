package terminal

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const forgottenAfter = 10 * time.Minute

type Executor struct {
	settings config.Node
	logger   *slog.Logger
	usage    usage
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{settings: settings, logger: logger}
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
		return "a terminal is in use"
	}
	return ""
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodTerminalOpen: e.open}
}

func (e *Executor) Run(context.Context, node.Caller) error {
	return nil
}

func (e *Executor) open(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.TerminalOpen
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the terminal request is not valid")
	}
	if request.Columns == 0 || request.Rows == 0 {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "a terminal needs at least one column and one row")
	}
	plan, err := e.prepare(ctx, request)
	if err != nil {
		return nil, err
	}
	console, err := start(plan, size{columns: request.Columns, rows: request.Rows})
	if err != nil {
		e.logger.Error("start a shell", "error", err)
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the shell could not be started")
	}
	defer e.usage.open()()
	exitCode, err := newSession(console, stream, &e.usage, e.logger).run(ctx)
	if err != nil {
		return nil, err
	}
	return nodelink.TerminalExit{ExitCode: exitCode}, nil
}
