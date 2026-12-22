package devices

import (
	"context"
	"errors"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const alertCategory = "devices"

type alert struct {
	deviceID string
	body     string
}

const (
	addedBody   = "Added to the tailnet"
	onlineBody  = "Now online"
	offlineBody = "Now offline"
)

type sighting struct {
	settled bool
	latest  bool
	missed  bool
}

type presence struct {
	started   bool
	sightings map[string]sighting
}

func (p *presence) next(observed []store.Device) []alert {
	var alerts []alert
	current := make(map[string]sighting, len(observed))
	for _, device := range observed {
		previous, known := p.sightings[device.ID]
		seen := sighting{settled: device.Online, latest: device.Online}
		switch {
		case !known && p.started:
			alerts = append(alerts, alert{deviceID: device.ID, body: addedBody})
		case known && previous.settled != device.Online && previous.latest != device.Online:
			seen.settled = previous.settled
		case known && previous.settled != device.Online:
			alerts = append(alerts, alert{deviceID: device.ID, body: stateBody(device.Online)})
		}
		current[device.ID] = seen
	}
	for deviceID, previous := range p.sightings {
		if _, found := current[deviceID]; !found && !previous.missed {
			previous.missed = true
			current[deviceID] = previous
		}
	}
	p.sightings = current
	p.started = true
	return alerts
}

func stateBody(online bool) string {
	if online {
		return onlineBody
	}
	return offlineBody
}

func (s *Service) sendAlerts(ctx context.Context, alerts []alert) {
	if len(alerts) == 0 {
		return
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		s.dependencies.Logger.Error("check whether alerts are on", "error", err)
		return
	}
	if !settings.AlertsEnabled {
		return
	}
	for _, pending := range alerts {
		if err := s.sendAlert(ctx, pending); err != nil {
			s.dependencies.Logger.Error("send a device alert", "device", pending.deviceID, "error", err)
		}
	}
}

func (s *Service) sendAlert(ctx context.Context, pending alert) error {
	device, err := s.Find(ctx, pending.deviceID)
	if errors.Is(err, core.ErrNotFound) || (err == nil && !device.AlertsEnabled) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.dependencies.Push.Send(ctx, core.Message{
		Title:           core.ShortName(device.Name),
		Body:            pending.body,
		Category:        alertCategory,
		Urgent:          true,
		Data:            map[string]string{"deviceId": device.ID},
		ExcludeDeviceID: device.ID,
	})
}
