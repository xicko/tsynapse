package adb

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	listTimeout    = 5 * time.Second
	connectTimeout = 30 * time.Second
	offlineTimeout = 8 * time.Second
	probeTimeout   = 3 * time.Second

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
	free     []string
	asking   []string
	obstacle obstacle
}

func (s *Service) look(ctx context.Context, device target) (report, standing) {
	found := standing{obstacle: obstacle{weight: nobodyTried, err: errNoNode()}}
	for report := range s.survey(ctx) {
		listed, isListed := report.find(device.serial)
		if isListed {
			s.learn(ctx, device.deviceID, report.nodeID, listed.State)
		}
		switch {
		case report.err != nil:
			found.obstacle = obstacle{weight: computerLeft, err: core.NodeError(report.err)}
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

func (t target) patience() time.Duration {
	if t.online {
		return connectTimeout
	}
	return offlineTimeout
}

func (t target) worthTrying(nodeIDs []string) []string {
	if t.online {
		return nodeIDs
	}
	return nodeIDs[:min(len(nodeIDs), 1)]
}

func (s *Service) confirm(ctx context.Context, nodeID string, device target) error {
	if device.online {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	probe := nodelink.ADBRun{Serial: device.serial, Arguments: []string{"shell", "true"}, TimeoutMS: probeTimeout.Milliseconds()}
	var result nodelink.ADBResult
	if err := s.call(ctx, nodeID, nodelink.MethodADBRun, probe, &result); err != nil || result.ExitCode != 0 || result.TimedOut {
		return errOffline()
	}
	return nil
}

func (s *Service) ready(ctx context.Context, device target) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, device.patience())
	defer cancel()
	connected, found := s.look(ctx, device)
	if connected.nodeID != "" {
		return connected.nodeID, s.confirm(ctx, connected.nodeID, device)
	}
	candidates, others := s.allowedFirst(ctx, device.deviceID, found.free)
	if len(found.asking) == 0 {
		candidates = append(candidates, others...)
	}
	inTheWay := found.obstacle
	for tried := range s.attempts(ctx, device.worthTrying(candidates), device) {
		switch {
		case tried.err != nil:
			inTheWay = inTheWay.or(obstacleTo(device, tried.err))
		case tried.device.State == stateReady:
			return tried.nodeID, nil
		case tried.device.State == stateUnauthorized:
			return "", s.errNotAllowed(ctx, tried.nodeID)
		default:
			inTheWay = inTheWay.or(obstacle{weight: phoneUnclear, err: errNotReady()})
		}
	}
	if len(found.asking) > 0 {
		return "", s.errNotAllowed(ctx, found.asking[0])
	}
	return "", inTheWay.explain(device)
}

func (s *Service) connect(ctx context.Context, device target) (ADBConnection, error) {
	ctx, cancel := context.WithTimeout(ctx, device.patience())
	defer cancel()
	connected, found := s.look(ctx, device)
	if listed, isListed := connected.find(device.serial); isListed {
		return toConnection(device.deviceID, connected.nodeID, listed), s.confirm(ctx, connected.nodeID, device)
	}
	allowed, others := s.allowedFirst(ctx, device.deviceID, found.free)
	var best ADBConnection
	inTheWay := found.obstacle
	for tried := range s.attempts(ctx, device.worthTrying(slices.Concat(allowed, others, found.asking)), device) {
		if tried.err != nil {
			inTheWay = inTheWay.or(obstacleTo(device, tried.err))
			continue
		}
		best = toConnection(device.deviceID, tried.nodeID, tried.device)
		if tried.device.State == stateReady || tried.device.State == stateUnauthorized {
			break
		}
	}
	if best.NodeID == "" {
		return ADBConnection{}, inTheWay.explain(device)
	}
	return best, nil
}

func toConnection(deviceID, nodeID string, device nodelink.ADBDevice) ADBConnection {
	connection := ADBConnection{DeviceID: deviceID, NodeID: nodeID, Serial: device.Serial, State: stateOther, Model: device.Model}
	switch device.State {
	case stateReady, stateOffline, stateUnauthorized:
		connection.State = device.State
	}
	return connection
}
