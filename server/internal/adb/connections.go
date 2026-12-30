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

func (s *Service) survey(ctx context.Context, search nodelink.ADBList) <-chan report {
	nodeIDs := s.linkedNodes()
	reports := make(chan report, len(nodeIDs))
	var asking sync.WaitGroup
	for _, nodeID := range nodeIDs {
		asking.Go(func() { reports <- s.ask(ctx, nodeID, search) })
	}
	go func() {
		asking.Wait()
		close(reports)
	}()
	return reports
}

func (s *Service) ask(ctx context.Context, nodeID string, search nodelink.ADBList) report {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	var listed nodelink.ADBDevices
	err := s.call(ctx, nodeID, nodelink.MethodADBDevices, search, &listed)
	found := report{nodeID: nodeID, devices: listed.Devices, err: err}
	if err != nil {
		return found
	}
	s.cables.keepOnly(found)
	if search.LooksForCables {
		for _, at := range plugsIn(found) {
			if _, isKnown := s.cables.ownerOf(at, s.dependencies.Now()); !isKnown {
				s.wonderAbout(ctx, at)
			}
		}
	}
	return found
}

func (s *Service) connections(ctx context.Context, search nodelink.ADBList) ([]ADBConnection, error) {
	owners, err := s.owners(ctx)
	if err != nil {
		return nil, err
	}
	var answered, failed []report
	var plugs []plug
	for report := range s.survey(ctx, search) {
		if report.err != nil {
			failed = append(failed, report)
			continue
		}
		answered = append(answered, report)
		plugs = append(plugs, plugsIn(report)...)
	}
	if len(failed) > 0 && len(answered) == 0 {
		return nil, core.NodeError(failed[0].err)
	}
	connections, onCables := []ADBConnection{}, s.ownersOf(ctx, plugs, search)
	for _, report := range answered {
		for _, device := range report.devices {
			deviceID := owners[device.Serial]
			if at, isPlugged := plugOf(report.nodeID, device); isPlugged {
				deviceID = onCables[at]
			}
			connections = append(connections, toConnection(deviceID, report.nodeID, device))
		}
	}
	for _, report := range failed {
		s.warnListing(report)
	}
	return s.bestFirst(ctx, connections), nil
}

func (s *Service) bestFirst(ctx context.Context, connections []ADBConnection) []ADBConnection {
	orders := map[string]nodeOrder{}
	for _, connection := range connections {
		if _, isKnown := orders[connection.DeviceID]; !isKnown && connection.DeviceID != "" {
			orders[connection.DeviceID] = s.orderFor(ctx, connection.DeviceID)
		}
	}
	linked, listed := s.linkedNodes(), slices.Clone(connections)
	connections = slices.DeleteFunc(connections, func(asking ADBConnection) bool {
		return asking.State == stateUnauthorized && slices.ContainsFunc(linked, func(nodeID string) bool {
			return orders[asking.DeviceID].isAllowed(nodeID) && !slices.ContainsFunc(listed, func(other ADBConnection) bool {
				return other.NodeID == nodeID && other.DeviceID == asking.DeviceID && other.State == stateUnauthorized
			})
		})
	})
	slices.SortFunc(connections, func(a, b ADBConnection) int {
		return cmp.Or(
			cablesFirst(a, b),
			cmp.Compare(orders[a.DeviceID].rankOf(a.NodeID), orders[b.DeviceID].rankOf(b.NodeID)),
			cmp.Compare(a.NodeID, b.NodeID), cmp.Compare(a.Serial, b.Serial),
		)
	})
	return connections
}

func cablesFirst(a, b ADBConnection) int {
	switch {
	case a.Cable == b.Cable:
		return 0
	case a.Cable:
		return -1
	default:
		return 1
	}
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
	order    nodeOrder
	free     []string
	asking   []string
	obstacle obstacle
}

func (s *Service) look(ctx context.Context, device target) (report, standing) {
	order := s.orderFor(ctx, device.deviceID)
	order.near = device.near
	found := standing{order: order, obstacle: obstacle{weight: nobodyTried, err: errNoNode()}}
	awaited := s.linkedNodes()
	reports := s.survey(ctx, nodelink.ADBList{})
	var best report
	var patience <-chan time.Time
	for {
		select {
		case <-patience:
			return best, found
		case report, isOpen := <-reports:
			if !isOpen {
				found.asking = order.sorted(found.asking)
				return best, found
			}
			awaited = slices.DeleteFunc(awaited, func(nodeID string) bool { return nodeID == report.nodeID })
			if s.note(ctx, device, report, &found) && (best.nodeID == "" || order.isBetter(report.nodeID, best.nodeID)) {
				best = report
			}
		}
		if best.nodeID == "" {
			continue
		}
		if !slices.ContainsFunc(awaited, func(nodeID string) bool { return order.isWorthMore(nodeID, best.nodeID) }) {
			return best, found
		}
		if patience == nil {
			patience = time.After(betterPatience)
		}
	}
}

func (s *Service) note(ctx context.Context, device target, report report, found *standing) (isReady bool) {
	listed, isListed := report.find(device.serial)
	if isListed {
		s.learn(ctx, device.deviceID, report.nodeID, listed.State)
	}
	switch {
	case report.err != nil:
		found.obstacle = obstacle{weight: computerLeft, err: core.NodeError(report.err)}
	case isListed && listed.State == stateReady:
		return true
	case isListed && listed.State == stateUnauthorized:
		found.asking = append(found.asking, report.nodeID)
	default:
		found.free = append(found.free, report.nodeID)
	}
	return false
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
	if device.isOnCable() {
		return device.plugged.nodeID, nil
	}
	ctx, cancel := context.WithTimeout(ctx, device.patience())
	defer cancel()
	connected, found := s.look(ctx, device)
	if connected.nodeID != "" {
		if better, isReady := s.changeOver(ctx, device, connected.nodeID, found); isReady {
			return better.nodeID, nil
		}
		return connected.nodeID, s.confirm(ctx, connected.nodeID, device)
	}
	candidates, others := found.order.allowedFirst(found.free)
	inTheWay := found.obstacle
	switch {
	case len(found.asking) > 0:
	case !device.asksNobody:
		candidates = append(candidates, others...)
	case len(candidates) == 0 && len(others) > 0:
		return "", errNoneAllowed()
	}
	for tried := range s.attempts(ctx, device.worthTrying(candidates), device) {
		switch {
		case tried.err != nil:
			inTheWay = inTheWay.or(s.obstacleAt(ctx, tried.nodeID, device, tried.err))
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
	if at := device.plugged; device.isOnCable() {
		return toConnection(device.deviceID, at.nodeID, nodelink.ADBDevice{Serial: at.serial, State: stateReady, Cable: at.cable}), nil
	}
	ctx, cancel := context.WithTimeout(ctx, device.patience())
	defer cancel()
	connected, found := s.look(ctx, device)
	if listed, isListed := connected.find(device.serial); isListed {
		if better, isReady := s.changeOver(ctx, device, connected.nodeID, found); isReady {
			return toConnection(device.deviceID, better.nodeID, better.device), nil
		}
		return toConnection(device.deviceID, connected.nodeID, listed), s.confirm(ctx, connected.nodeID, device)
	}
	allowed, others := found.order.allowedFirst(found.free)
	var best ADBConnection
	inTheWay := found.obstacle
	for tried := range s.attempts(ctx, device.worthTrying(slices.Concat(allowed, others, found.asking)), device) {
		if tried.err != nil {
			inTheWay = inTheWay.or(s.obstacleAt(ctx, tried.nodeID, device, tried.err))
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
	connection := ADBConnection{DeviceID: deviceID, NodeID: nodeID, Serial: device.Serial, State: stateOther, Model: device.Model, Cable: device.Cable != "", Fingerprint: device.Fingerprint}
	switch device.State {
	case stateReady, stateOffline, stateUnauthorized:
		connection.State = device.State
	}
	return connection
}
