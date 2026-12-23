package devices

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	alertCategory  = "devices"
	alertUsefulFor = time.Hour
)

type alert struct {
	deviceID string
	body     string
}

type toldAlert struct {
	alert
	name string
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
		case known && previous.settled != device.Online && (device.Online || !device.KeyExpired):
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
	var told []toldAlert
	for _, pending := range alerts {
		device, err := s.Find(ctx, pending.deviceID)
		switch {
		case err == nil && device.AlertsEnabled:
			told = append(told, toldAlert{alert: pending, name: device.DisplayName()})
		case err != nil && !errors.Is(err, core.ErrNotFound):
			s.dependencies.Logger.Error("read the device of an alert", "device", pending.deviceID, "error", err)
		}
	}
	if len(told) == 0 {
		return
	}
	message := alertMessage(told)
	message.ExpiresAt = s.dependencies.Now().Add(alertUsefulFor)
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		s.dependencies.Logger.Error("send device alerts", "devices", len(told), "error", err)
	}
}

func alertMessage(told []toldAlert) core.Message {
	if len(told) == 1 {
		only := told[0]
		return core.Message{
			Title:           only.name,
			Body:            only.body,
			Category:        alertCategory,
			Key:             "device:" + only.deviceID,
			Urgent:          true,
			Data:            map[string]string{"deviceId": only.deviceID},
			ExcludeDeviceID: only.deviceID,
		}
	}
	var parts []string
	for _, body := range []string{offlineBody, onlineBody, addedBody} {
		var names []string
		for _, one := range told {
			if one.body == body {
				names = append(names, one.name)
			}
		}
		slices.Sort(names)
		if len(names) > 0 {
			parts = append(parts, body+": "+strings.Join(names, ", "))
		}
	}
	return core.Message{
		Title:    fmt.Sprintf("%d devices", len(told)),
		Body:     strings.Join(parts, "\n"),
		Category: alertCategory,
		Key:      "devices",
		Urgent:   true,
	}
}
