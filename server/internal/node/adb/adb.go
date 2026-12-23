package adb

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/adb/policy"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	defaultTimeout = 30 * time.Second
	longestTimeout = 5 * time.Minute
)

type Executor struct {
	settings config.Node
	logger   *slog.Logger
	commands slots
	controls slots

	connections openConnections
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{
		settings: settings,
		logger:   logger,
		commands: make(slots, commandLimit),
		controls: make(slots, controlLimit),
	}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityADB
}

func (e *Executor) Available(ctx context.Context) error {
	_, err := e.program(ctx)
	return err
}

func (e *Executor) program(ctx context.Context) (string, error) {
	path, err := tools.Find(ctx, e.settings.ADBPath)
	if err != nil {
		return "", fmt.Errorf("%w. Install the Android platform tools, or set TSYN_ADB_PATH", err)
	}
	return path, nil
}

func (e *Executor) Check(ctx context.Context) error {
	return e.Available(ctx)
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodADBDevices: e.devices,
		nodelink.MethodADBConnect: e.connect,
		nodelink.MethodADBRun:     e.run,
	}
}

func (e *Executor) run(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.ADBRun
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errInvalidRequest
	}
	if request.Serial == "" || strings.HasPrefix(request.Serial, "-") || strings.ContainsRune(request.Serial, 0) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the serial is not valid")
	}
	if _, err := policy.Check(request.Arguments); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "%s", err)
	}
	if request.TimeoutMS < 0 {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the timeout is negative")
	}
	arguments := append([]string{"-s", request.Serial}, request.Arguments...)
	e.connections.use(request.Serial)
	defer e.connections.use(request.Serial)
	return e.command(ctx, timeoutFor(request.TimeoutMS), request.Input, arguments...)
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
