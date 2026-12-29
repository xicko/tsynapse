package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/node/comeback"
	"github.com/xicko/tsynapse/server/internal/node/filerequests"
	"github.com/xicko/tsynapse/server/internal/node/filesearch"
	"github.com/xicko/tsynapse/server/internal/node/packages"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/projects"
	"github.com/xicko/tsynapse/server/internal/node/room"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const forgottenAfter = 10 * time.Minute

var (
	errNotValid = nodelink.Errorf(nodelink.CodeInvalid, "the terminal request is not valid")
	errNotOpen  = nodelink.Errorf(nodelink.CodeNotFound, "the terminal is not open on this computer")
)

type Executor struct {
	settings config.Node
	logger   *slog.Logger
	kind     kind
	tmux     tmux.Server
	keeper   *tmux.Keeper
	limits   limits
	usage    usage
	requests *filerequests.Requests
	pictures func() (folder string, err error)
	programs processes.Programs
	agents   func(ctx context.Context) (agenthooks.Agents, error)
	before   atomic.Pointer[comeback.Keeper]
	disks    atomic.Pointer[room.Watcher]

	taking     sync.Mutex
	hasTakenUp bool
	refusals   int

	mutex  sync.Mutex
	closed bool
	kept   map[string]*session
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	created := &Executor{settings: settings, logger: logger, tmux: tmux.OfTheOwner(), limits: defaultLimits, pictures: pastedPictures, agents: agenthooks.Here, kept: map[string]*session{}}
	created.requests = filerequests.New(settings, logger, nodelink.MethodFileNotSent)
	created.kind = created.shells()
	created.keeper = keeperFor(settings.StateDir)
	return created
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityTerminal
}

func (e *Executor) Available(ctx context.Context) error {
	if err := supported(); err != nil {
		return err
	}
	if _, err := findShell(ctx, e.settings.Shell); err != nil {
		return err
	}
	return e.takeUp(ctx)
}

func (e *Executor) Busy() string {
	if e.usage.isWithin(forgottenAfter) {
		return e.kind.busy
	}
	return e.sends()
}

func (e *Executor) Holds() string {
	if e.usage.needsNode() {
		return e.kind.held
	}
	return e.sends()
}

func (e *Executor) sends() string {
	if e.requests != nil && e.requests.IsRunning() {
		return "a file is sent"
	}
	return ""
}

func (e *Executor) Handlers(hub node.Caller) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{
		e.kind.open: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.open(ctx, hub, body, stream)
		},
		e.kind.join: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.join(ctx, hub, body, stream)
		},
		e.kind.close: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return nil, e.close(ctx, hub, body)
		},
	}
	if e.kind.more != nil {
		maps.Copy(handlers, e.kind.more(hub))
	}
	return handlers
}

func (e *Executor) onlyForShells(hub node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodTerminalFolders: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return completeFolder(ctx, body)
		},
		nodelink.MethodTerminalPicture: func(ctx context.Context, _ json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.takePicture(ctx, stream)
		},
		nodelink.MethodTerminalRun: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.run(ctx, body, stream)
		},
		nodelink.MethodFileSearch:       filesearch.Handle,
		nodelink.MethodTerminalProjects: projects.Handle,
		nodelink.MethodPackages:         packages.Handle,
		nodelink.MethodPackageFile:      packages.SetUp(e.settings.StateDir),
		nodelink.MethodRunningPrograms: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.largestPrograms(ctx)
		},
		nodelink.MethodEndProgram: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.endProgram(ctx, body)
		},
		nodelink.MethodNotBackList: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			return e.notBack()
		},
		nodelink.MethodGrownFolder: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			return e.grownFolder(), nil
		},
		nodelink.MethodStartAgain: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return nil, e.chooseNotBack(ctx, body, func(ctx context.Context, before *comeback.Keeper, id string) error { return before.StartAgain(ctx, id) })
		},
		nodelink.MethodLeaveOff: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return nil, e.chooseNotBack(ctx, body, func(_ context.Context, before *comeback.Keeper, id string) error { return before.Forget(id) })
		},
		nodelink.MethodFileRequest: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.requests.Take(ctx, node.HubOf(hub), body)
		},
		nodelink.MethodTerminalWatch: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.watchAgents(ctx, body)
		},
		nodelink.MethodTmuxList: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.listTmux(ctx, hub)
		},
		nodelink.MethodTmuxAttach: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			return e.attachTmux(ctx, hub, body, stream)
		},
		nodelink.MethodTmuxChange: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.changeTmux(ctx, hub, body)
		},
		nodelink.MethodTmuxEnd: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return nil, e.endTmux(ctx, body)
		},
	}
}

func (e *Executor) open(ctx context.Context, hub node.Caller, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.TerminalOpen
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errNotValid
	}
	if err := check(request); err != nil {
		return nil, err
	}
	plan, err := e.kind.prepare(ctx, request)
	if err != nil {
		return nil, err
	}
	return e.begin(ctx, hub, request, plan, nil, stream)
}

func check(request nodelink.TerminalOpen) error {
	if request.KeepAs != "" && uuid.Validate(request.KeepAs) != nil {
		return errNotValid
	}
	if request.Columns == 0 || request.Rows == 0 {
		return nodelink.Errorf(nodelink.CodeInvalid, "a terminal needs at least one column and one row")
	}
	return nil
}

func (e *Executor) begin(ctx context.Context, hub node.Caller, request nodelink.TerminalOpen, plan launch, shows *attachment, stream *nodelink.Stream) (any, error) {
	console, err := e.start(ctx, hub, request, plan, shows)
	if err != nil {
		plan.end()
		e.logger.Error("start a shell", "error", err)
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the shell could not be started")
	}
	opened := newSession(request.KeepAs, node.HubOf(hub), console, &e.usage, e.logger)
	opened.program = plan.program
	opened.shows = shows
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

func (e *Executor) start(ctx context.Context, hub node.Caller, request nodelink.TerminalOpen, plan launch, shows *attachment) (console, error) {
	if e.keeper != nil && request.KeepAs != "" && !request.WithoutTmux && shows == nil {
		kept, err := e.startKept(ctx, node.HubOf(hub), request, plan)
		if err == nil {
			return kept, nil
		}
		if !errors.Is(err, tmux.ErrNoKeeper) {
			e.logger.Warn("tmux does not take a new terminal, so this one ends with the node", "error", err)
		}
	}
	plan.environment = append(plan.environment, endsWithNode+"=yes")
	return startDirect(plan, size{columns: request.Columns, rows: request.Rows})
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
		return nil, errNotValid
	}
	found := e.find(hub, request.TerminalID)
	if found == nil {
		return nil, errNotOpen
	}
	return found.serve(ctx, stream, request.After, request.Watched)
}

func (e *Executor) close(ctx context.Context, hub node.Caller, body json.RawMessage) error {
	var request nodelink.TerminalClose
	if err := json.Unmarshal(body, &request); err != nil {
		return errNotValid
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
