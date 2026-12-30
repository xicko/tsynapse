package adb

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/adb/policy"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/adb/cables"
	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/node/adb/usual"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	defaultTimeout = 30 * time.Second
	longestTimeout = 5 * time.Minute
)

type Executor struct {
	settings    config.Node
	logger      *slog.Logger
	environment []string
	isSimulated bool
	commands    slots
	controls    slots

	phones      *ownserver.Servers
	cables      *cables.Servers
	usual       *usual.Leaving
	connections openConnections
	helpers     helpers
	live        []LiveViews
	fingerprint func() (string, error)
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	executor := &Executor{
		settings: settings,
		logger:   logger,
		commands: make(slots, commandLimit),
		controls: make(slots, controlLimit),

		fingerprint: ownFingerprint,
	}
	executor.phones = ownserver.NewLingering(settings.StateDir, "phones", executor.Program)
	executor.cables = cables.New(settings.StateDir, usual.Find(), executor.Program)
	executor.usual = usual.NewLeaving(usual.Find(), settings.StateDir)
	return executor
}

func NewSimulated(socket string, settings config.Node, logger *slog.Logger, environment ...string) *Executor {
	executor := New(settings, logger)
	executor.isSimulated = true
	executor.environment = append([]string{"ADB_SERVER_SOCKET=" + socket}, environment...)
	return executor
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityADB
}

func (e *Executor) Available(ctx context.Context) error {
	_, err := e.Program(ctx)
	return err
}

func (e *Executor) Program(ctx context.Context) (string, error) {
	path, err := tools.Find(ctx, e.settings.ADBPath)
	if err != nil {
		return "", howToInstall(runtime.GOOS, e.settings.ADBPath, err, isFound(ctx))
	}
	return path, nil
}

func (e *Executor) Check(ctx context.Context) error {
	return e.Available(ctx)
}

func (e *Executor) Handlers(hub node.Caller) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{
		nodelink.MethodADBDevices: e.devices,
		nodelink.MethodADBConnect: e.connect,
		nodelink.MethodADBPair:    e.pair,
		nodelink.MethodADBRun:     e.run,
		nodelink.MethodADBLook:    e.look,
		nodelink.MethodADBInstall: e.install,
	}
	for _, views := range e.live {
		maps.Copy(handlers, views.Handlers(hub))
	}
	return handlers
}

func (e *Executor) run(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.ADBRun
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errInvalidRequest
	}
	if err := checkCommand(request.Serial, request.Arguments); err != nil {
		return nil, err
	}
	if request.TimeoutMS < 0 {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the timeout is negative")
	}
	return e.do(ctx, request.Serial, timeoutFor(request.TimeoutMS), request.Input, request.Arguments...)
}

func (e *Executor) Do(ctx context.Context, serial string, timeout time.Duration, arguments ...string) (nodelink.ADBResult, error) {
	if err := checkCommand(serial, arguments); err != nil {
		return nodelink.ADBResult{}, err
	}
	return e.do(ctx, serial, timeout, "", arguments...)
}

func (e *Executor) do(ctx context.Context, serial string, timeout time.Duration, input string, arguments ...string) (nodelink.ADBResult, error) {
	e.connections.use(serial)
	defer e.connections.use(serial)
	return e.command(ctx, serial, timeout, input, arguments...)
}

func toPhone(serial string, arguments []string) []string {
	if serial == "" {
		return arguments
	}
	if cable, isOnCable := nodelink.CableIn(serial); isOnCable {
		return slices.Concat([]string{"-t", cable.Transport}, arguments)
	}
	return slices.Concat([]string{"-s", serial}, arguments)
}

func checkCommand(serial string, arguments []string) error {
	if serial == "" || strings.HasPrefix(serial, "-") || strings.ContainsRune(serial, 0) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the serial is not valid")
	}
	if _, err := policy.Check(arguments); err != nil {
		return nodelink.Errorf(nodelink.CodeInvalid, "%s", err)
	}
	return nil
}

func timeoutFor(milliseconds int64) time.Duration {
	switch {
	case milliseconds == 0:
		return defaultTimeout
	case milliseconds >= longestTimeout.Milliseconds():
		return longestTimeout
	default:
		return time.Duration(milliseconds) * time.Millisecond
	}
}

var errInvalidRequest = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")
