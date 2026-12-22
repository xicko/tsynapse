package adb

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	reconnectInterval   = 10 * time.Minute
	connectionsPerNode  = 4
	autoConnectDeadline = 30 * time.Second
)

type eventSource interface {
	Subscribe() *events.Subscription
	Unsubscribe(subscription *events.Subscription)
}

var (
	_ eventSource = (*events.Hub)(nil)

	errNoSubscriptions = errors.New("connect adb when a node links: the events cannot be followed")
)

func (s *Service) Run(ctx context.Context) error {
	source, followed := s.dependencies.Events.(eventSource)
	if !followed {
		return errNoSubscriptions
	}
	subscription := source.Subscribe()
	defer func() { source.Unsubscribe(subscription) }()

	var passes sync.WaitGroup
	defer passes.Wait()
	connect := func(nodeIDs []string) {
		passes.Go(func() { s.connectAll(ctx, nodeIDs) })
	}
	ticker := time.NewTicker(reconnectInterval)
	defer ticker.Stop()

	connect(s.linkedNodes())
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			connect(s.linkedNodes())
		case message, open := <-subscription.Messages():
			if !open {
				subscription = source.Subscribe()
				connect(s.linkedNodes())
				continue
			}
			if nodeID, updated := updatedNode(message); updated && slices.Contains(s.linkedNodes(), nodeID) {
				connect([]string{nodeID})
			}
		}
	}
}

func (s *Service) linkedNodes() []string {
	return s.dependencies.Nodes.WithCapability(nodelink.CapabilityADB)
}

func updatedNode(message []byte) (string, bool) {
	var event struct {
		Type events.Type     `json:"type"`
		Data events.NodeData `json:"data"`
	}
	if err := json.Unmarshal(message, &event); err != nil {
		return "", false
	}
	return event.Data.NodeID, event.Type == events.NodeUpdated
}

func (s *Service) connectAll(ctx context.Context, nodeIDs []string) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		s.dependencies.Logger.Error("list devices to connect over adb", "error", err)
		return
	}
	var targets []target
	for _, device := range devices {
		serial, reachable := serialOf(device)
		if reachable && device.Online && strings.EqualFold(device.OS, "android") {
			targets = append(targets, target{deviceID: device.ID, serial: serial})
		}
	}
	if len(targets) == 0 {
		return
	}
	var connecting sync.WaitGroup
	for _, nodeID := range nodeIDs {
		connecting.Go(func() { s.connectMissing(ctx, nodeID, targets) })
	}
	connecting.Wait()
}

func (s *Service) connectMissing(ctx context.Context, nodeID string, targets []target) {
	current := s.ask(ctx, nodeID)
	if current.err != nil {
		s.dependencies.Logger.Warn("list adb devices on a node", "node", nodeID, "error", current.err)
		return
	}
	var connecting errgroup.Group
	connecting.SetLimit(connectionsPerNode)
	for _, missing := range targets {
		if device, listed := current.find(missing.serial); listed && device.State != stateOffline {
			continue
		}
		connecting.Go(func() error {
			ctx, cancel := context.WithTimeout(ctx, autoConnectDeadline)
			defer cancel()
			if _, err := s.connectOn(ctx, nodeID, missing.serial); err != nil {
				s.dependencies.Logger.Debug("connect adb to a device", "device", missing.deviceID, "node", nodeID, "error", err)
			}
			return nil
		})
	}
	_ = connecting.Wait()
}
