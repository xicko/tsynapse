package adb

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	askInterval = 10 * time.Minute
	askDeadline = 30 * time.Second
	askedFor    = 365 * 24 * time.Hour
)

type eventSource interface {
	Subscribe() *events.Subscription
	Unsubscribe(subscription *events.Subscription)
}

var (
	_ eventSource = (*events.Stream)(nil)

	errNoSubscriptions = errors.New("connect adb when a computer links: the events cannot be followed")
)

func (s *Service) Run(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return s.followPhones(ctx) })
	group.Go(func() error { return s.followBatteries(ctx) })
	return group.Wait()
}

func (s *Service) followPhones(ctx context.Context) error {
	source, followed := s.dependencies.Events.(eventSource)
	if !followed {
		return errNoSubscriptions
	}
	subscription := source.Subscribe()
	defer func() { source.Unsubscribe(subscription) }()
	ticker := time.NewTicker(askInterval)
	defer ticker.Stop()

	asked := map[string]time.Time{}
	s.askNewPhones(ctx, asked)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.askNewPhones(ctx, asked)
		case message, open := <-subscription.Messages():
			if !open {
				subscription = source.Subscribe()
			}
			if !open || changesPhones(message) {
				s.askNewPhones(ctx, asked)
			}
		}
	}
}

func (s *Service) linkedNodes() []string {
	return s.dependencies.Nodes.WithCapability(nodelink.CapabilityADB)
}

func changesPhones(message []byte) bool {
	var event struct {
		Type events.Type `json:"type"`
	}
	if err := json.Unmarshal(message, &event); err != nil {
		return false
	}
	return slices.Contains([]events.Type{events.NodeUpdated, events.DeviceUpdated, events.DevicesSynced}, event.Type)
}

func (s *Service) askNewPhones(ctx context.Context, rested map[string]time.Time) {
	if len(s.linkedNodes()) == 0 {
		return
	}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		s.dependencies.Logger.Error("list devices to ask for adb", "error", err)
		return
	}
	var asking errgroup.Group
	now := time.Now()
	next := make([]time.Time, len(devices))
	for index, device := range devices {
		phone, reachable := targetOf(device)
		serial := phone.serial
		mayBeAsked := reachable && device.Online && strings.EqualFold(device.OS, "android") && !device.ADBGuessed && !device.BelongsToOther
		if !mayBeAsked || now.Before(rested[serial]) {
			continue
		}
		asking.Go(func() error {
			next[index] = now.Add(askInterval)
			if s.askOnce(ctx, phone) {
				next[index] = now.Add(askedFor)
			}
			return nil
		})
	}
	_ = asking.Wait()
	for index, device := range devices {
		if serial, reachable := serialOf(device); reachable && !next[index].IsZero() {
			rested[serial] = next[index]
		}
	}
}

func (s *Service) askOnce(ctx context.Context, phone target) bool {
	ctx, cancel := context.WithTimeout(ctx, askDeadline)
	defer cancel()
	granted, err := s.permissions.store.list(ctx, phone.deviceID)
	if err != nil {
		s.dependencies.Logger.Error("read adb permissions", "device", phone.deviceID, "error", err)
		return false
	}
	if len(granted) > 0 {
		return true
	}
	connected, found := s.look(ctx, phone)
	if connected.nodeID != "" || len(found.asking) > 0 {
		return true
	}
	for tried := range s.attempts(ctx, found.order.sorted(found.free), phone) {
		if tried.err == nil {
			return true
		}
		s.dependencies.Logger.Debug("ask a phone to allow adb", "device", phone.deviceID, "node", tried.nodeID, "error", shortened(tried.err))
	}
	return false
}
