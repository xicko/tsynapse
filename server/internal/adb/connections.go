package adb

import (
	"cmp"
	"context"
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
	nodeIDs := s.dependencies.Nodes.WithCapability(nodelink.CapabilityADB)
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
	err := s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodADBDevices, struct{}{}, &listed)
	return report{nodeID: nodeID, devices: listed.Devices, err: err}
}

func (s *Service) connections(ctx context.Context) ([]ADBConnection, error) {
	owners, err := s.owners(ctx)
	if err != nil {
		return nil, err
	}
	connections := []ADBConnection{}
	answered := false
	var failure error
	for report := range s.survey(ctx) {
		if report.err != nil {
			s.dependencies.Logger.Warn("list adb devices on a node", "node", report.nodeID, "error", report.err)
			failure = report.err
			continue
		}
		answered = true
		for _, device := range report.devices {
			connections = append(connections, toConnection(owners[device.Serial], report.nodeID, device))
		}
	}
	if failure != nil && !answered {
		return nil, core.NodeError(failure)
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

func (s *Service) ready(ctx context.Context, serial string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	var candidates []string
	unauthorized := false
	failure := errNoNode()
	for report := range s.survey(ctx) {
		device, listed := report.find(serial)
		switch {
		case report.err != nil:
			failure = core.NodeError(report.err)
		case listed && device.State == stateReady:
			return report.nodeID, nil
		case listed && device.State == stateUnauthorized:
			unauthorized = true
		default:
			candidates = append(candidates, report.nodeID)
		}
	}
	slices.Sort(candidates)
	for _, nodeID := range candidates {
		device, err := s.connectOn(ctx, nodeID, serial)
		switch {
		case err != nil:
			failure = core.NodeError(err)
		case device.State == stateReady:
			return nodeID, nil
		case device.State == stateUnauthorized:
			unauthorized = true
		default:
			failure = huma.Error503ServiceUnavailable("the device is not ready for ADB yet")
		}
	}
	if unauthorized {
		return "", huma.Error409Conflict("the device has not allowed ADB from this node, accept the prompt on its screen")
	}
	return "", failure
}

func (s *Service) connect(ctx context.Context, device target) (ADBConnection, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	for report := range s.survey(ctx) {
		if found, listed := report.find(device.serial); listed && found.State == stateReady {
			return toConnection(device.deviceID, report.nodeID, found), nil
		}
	}
	var best ADBConnection
	failure := errNoNode()
	for _, nodeID := range s.dependencies.Nodes.WithCapability(nodelink.CapabilityADB) {
		connected, err := s.connectOn(ctx, nodeID, device.serial)
		if err != nil {
			failure = core.NodeError(err)
			continue
		}
		if connected.State == stateReady || best.NodeID == "" {
			best = toConnection(device.deviceID, nodeID, connected)
		}
		if connected.State == stateReady {
			break
		}
	}
	if best.NodeID == "" {
		return ADBConnection{}, failure
	}
	return best, nil
}

func (s *Service) connectOn(ctx context.Context, nodeID, serial string) (nodelink.ADBDevice, error) {
	release, err := s.connecting.acquire(ctx, nodeID+" "+serial)
	if err != nil {
		return nodelink.ADBDevice{}, err
	}
	defer release()
	var device nodelink.ADBDevice
	err = s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: serial}, &device)
	return device, err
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
