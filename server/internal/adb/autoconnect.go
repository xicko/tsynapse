package adb

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	reconnectInterval   = 10 * time.Minute
	linkCheckInterval   = 2 * time.Second
	connectionsPerNode  = 4
	autoConnectDeadline = 30 * time.Second
)

func (s *Service) Run(ctx context.Context) error {
	var passes sync.WaitGroup
	defer passes.Wait()
	ticker := time.NewTicker(linkCheckInterval)
	defer ticker.Stop()

	var known []string
	due := time.Now()
	for {
		linked := s.dependencies.Nodes.WithCapability(nodelink.CapabilityADB)
		waiting := slices.DeleteFunc(slices.Clone(linked), func(nodeID string) bool { return slices.Contains(known, nodeID) })
		if now := time.Now(); !now.Before(due) {
			waiting, due = linked, now.Add(reconnectInterval)
		}
		if len(waiting) > 0 {
			passes.Go(func() { s.connectAll(ctx, waiting) })
		}
		known = linked
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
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
