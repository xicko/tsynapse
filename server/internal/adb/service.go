package adb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/adb/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	commandTimeout = 30 * time.Second
	hubGrace       = 5 * time.Second
)

type Service struct {
	dependencies core.Dependencies
	connecting   *keyedLocks
	typing       *keyedLocks
	permissions  *permissions
	changes      *restingChanges
	cables       *cables
	proving      singleflight.Group
	hubAddresses func() []string
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		connecting:   newKeyedLocks(),
		typing:       newKeyedLocks(),
		permissions:  newPermissions(storedGrants{queries: store.New(dependencies.Database), now: dependencies.Now}),
		changes:      newRestingChanges(),
		cables:       newCables(),
		hubAddresses: func() []string { return nil },
	}
}

type target struct {
	deviceID   string
	serial     string
	port       int
	guessed    bool
	pairs      bool
	isOff      bool
	mayBeOn    bool
	online     bool
	near       bool
	asksNobody bool
	plugged    plug
}

func (t target) isOnCable() bool {
	return t.plugged != plug{}
}

func (t target) through(at plug) target {
	t.serial, t.guessed, t.plugged = at.name(), false, at
	return t
}

func (t target) mayNeedPairing() bool {
	return t.pairs || t.port != usualPort
}

func targetOf(device core.Device) (target, bool) {
	serial, reachable := serialOf(device)
	return target{
		deviceID: device.ID,
		serial:   serial,
		port:     device.ADBPort,
		guessed:  device.ADBGuessed,
		pairs:    device.ADBPairs,
		isOff:    device.DebuggingIsOff,
		mayBeOn:  device.DebuggingMayBeOn,
		online:   device.Online,
	}, reachable
}

func (s *Service) find(ctx context.Context, deviceID string) (target, error) {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		return target{}, huma.Error404NotFound("the device does not exist")
	}
	if err != nil {
		return target{}, fmt.Errorf("find the device: %w", err)
	}
	found, reachable := targetOf(device)
	if at, isIn := s.pluggedIn(ctx, device); isIn {
		return found.through(at), nil
	}
	if !reachable && found.isOff {
		return target{}, errDebuggingOff(found.debuggingDetail())
	}
	if !reachable {
		return target{}, core.Problem(http.StatusConflict, noPort, noPortDetail)
	}
	return found, nil
}

func serialOf(device core.Device) (string, bool) {
	if !device.Address.IsValid() || device.ADBPort < 1 || device.ADBPort > 65535 {
		return "", false
	}
	return netip.AddrPortFrom(device.Address.Unmap(), uint16(device.ADBPort)).String(), true
}

func (s *Service) execute(ctx context.Context, nodeID, serial, input string, arguments []string) (nodelink.ADBResult, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout+hubGrace)
	defer cancel()
	request := nodelink.ADBRun{
		Serial:    serial,
		Arguments: arguments,
		Input:     input,
		TimeoutMS: commandTimeout.Milliseconds(),
	}
	var result nodelink.ADBResult
	err := s.call(ctx, nodeID, nodelink.MethodADBRun, request, &result)
	if nodelink.HasCode(err, nodelink.CodeUnavailable) && strings.Contains(err.Error(), didNotFinish) {
		return result, s.errOlderNode(ctx, nodeID)
	}
	return result, core.NodeError(err)
}

func (s *Service) call(ctx context.Context, nodeID, method string, parameters, result any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.dependencies.Nodes.Call(ctx, nodeID, method, parameters, result)
}

func (s *Service) record(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(context.WithoutCancel(ctx), action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record an adb command", "action", action, "device", deviceID, "error", err)
	}
}

func outcomeOf(err error) core.Outcome {
	if err != nil {
		return core.Failed
	}
	return core.Succeeded
}
