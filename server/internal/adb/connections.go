package adb

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	listTimeout    = 5 * time.Second
	connectTimeout = 45 * time.Second

	stateReady        = "device"
	stateOffline      = "offline"
	stateUnauthorized = "unauthorized"
	stateOther        = "other"
)

type report struct {
	nodeID  string
	devices []nodelink.ADBDevice
	err     error
}

func (r report) find(serial string) (nodelink.ADBDevice, bool) {
	for _, device := range r.devices {
		if device.Serial == serial {
			return device, true
		}
	}
	return nodelink.ADBDevice{}, false
}

func (s *Service) survey(ctx context.Context) <-chan report {
	nodeIDs := s.linkedNodes()
	reports := make(chan report, len(nodeIDs))
	var asking sync.WaitGroup
	for _, nodeID := range nodeIDs {
		asking.Go(func() { reports <- s.ask(ctx, nodeID) })
	}
	go func() {
		asking.Wait()
		close(reports)
	}()
	return reports
}

func (s *Service) ask(ctx context.Context, nodeID string) report {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	var listed nodelink.ADBDevices
	err := s.call(ctx, nodeID, nodelink.MethodADBDevices, struct{}{}, &listed)
	return report{nodeID: nodeID, devices: listed.Devices, err: err}
}

func (s *Service) connections(ctx context.Context) ([]ADBConnection, error) {
	owners, err := s.owners(ctx)
	if err != nil {
		return nil, err
	}
	connections := []ADBConnection{}
	answered := false
	var failed []report
	for report := range s.survey(ctx) {
		if report.err != nil {
			failed = append(failed, report)
			continue
		}
		answered = true
		for _, device := range report.devices {
			connections = append(connections, toConnection(owners[device.Serial], report.nodeID, device))
		}
	}
	if len(failed) > 0 && !answered {
		return nil, core.NodeError(failed[0].err)
	}
	for _, report := range failed {
		s.warnListing(report)
	}
	slices.SortFunc(connections, func(a, b ADBConnection) int {
		return cmp.Or(cmp.Compare(a.NodeID, b.NodeID), cmp.Compare(a.Serial, b.Serial))
	})
	return connections, nil
}

func (s *Service) owners(ctx context.Context) (map[string]string, error) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, err
	}
	owners := map[string]string{}
	for _, device := range devices {
		if serial, reachable := serialOf(device); reachable {
			owners[serial] = device.ID
		}
	}
	return owners, nil
}

type standing struct {
	free    []string
	asking  []string
	failure error
}

func (s *Service) look(ctx context.Context, device target) (report, standing) {
	found := standing{failure: errNoNode()}
	for report := range s.survey(ctx) {
		listed, isListed := report.find(device.serial)
		if isListed {
			s.learn(ctx, device.deviceID, report.nodeID, listed.State)
		}
		switch {
		case report.err != nil:
			found.failure = core.NodeError(report.err)
		case isListed && listed.State == stateReady:
			return report, found
		case isListed && listed.State == stateUnauthorized:
			found.asking = append(found.asking, report.nodeID)
		default:
			found.free = append(found.free, report.nodeID)
		}
	}
	slices.Sort(found.asking)
	return report{}, found
}

func (s *Service) ready(ctx context.Context, device target) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	connected, found := s.look(ctx, device)
	if connected.nodeID != "" {
		return connected.nodeID, nil
	}
	candidates, others := s.allowedFirst(ctx, device.deviceID, found.free)
	if len(found.asking) == 0 {
		candidates = append(candidates, others...)
	}
	failure := found.failure
	for tried := range s.attempts(ctx, candidates, device) {
		switch {
		case tried.err != nil:
			failure = core.NodeError(tried.err)
		case tried.device.State == stateReady:
			return tried.nodeID, nil
		case tried.device.State == stateUnauthorized:
			return "", s.errNotAllowed(ctx, tried.nodeID)
		default:
			failure = huma.Error503ServiceUnavailable("the device is not ready for ADB yet")
		}
	}
	if len(found.asking) > 0 {
		return "", s.errNotAllowed(ctx, found.asking[0])
	}
	return "", failure
}

func (s *Service) connect(ctx context.Context, device target) (ADBConnection, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	connected, found := s.look(ctx, device)
	if listed, isListed := connected.find(device.serial); isListed {
		return toConnection(device.deviceID, connected.nodeID, listed), nil
	}
	allowed, others := s.allowedFirst(ctx, device.deviceID, found.free)
	var best ADBConnection
	failure := found.failure
	for tried := range s.attempts(ctx, slices.Concat(allowed, others, found.asking), device) {
		if tried.err != nil {
			failure = core.NodeError(tried.err)
			continue
		}
		best = toConnection(device.deviceID, tried.nodeID, tried.device)
		if tried.device.State == stateReady || tried.device.State == stateUnauthorized {
			break
		}
	}
	if best.NodeID == "" {
		return ADBConnection{}, failure
	}
	return best, nil
}

func (s *Service) errNotAllowed(ctx context.Context, nodeID string) error {
	name := nodeID
	if node, err := s.dependencies.Devices.Find(ctx, nodeID); err == nil {
		name = core.ShortName(node.Name)
	}
	return huma.Error409Conflict(fmt.Sprintf("the device has not allowed %s yet, accept the prompt on its screen", name))
}

func toConnection(deviceID, nodeID string, device nodelink.ADBDevice) ADBConnection {
	connection := ADBConnection{DeviceID: deviceID, NodeID: nodeID, Serial: device.Serial, State: stateOther, Model: device.Model}
	switch device.State {
	case stateReady, stateOffline, stateUnauthorized:
		connection.State = device.State
	}
	return connection
}

func errNoNode() error {
	return huma.Error503ServiceUnavailable("no node that can run ADB is connected")
}
