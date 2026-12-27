package devices

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	alertCategory  = "devices"
	alertUsefulFor = time.Hour
)

type alert struct {
	deviceID string
	body     wording.Text
}

type toldAlert struct {
	alert
	name      string
	character string
}

var (
	onlineBody  = wording.Say("Now online")
	offlineBody = wording.Say("Now offline")
)

type sighting struct {
	settled bool
	latest  bool
	missed  bool
	asked   *powerChange
	untold  bool
}

type presence struct {
	sightings map[string]sighting
}

func (p *presence) next(observed []store.Device, power *powerChanges, now time.Time) []alert {
	var alerts []alert
	current := make(map[string]sighting, len(observed))
	for _, device := range observed {
		previous, known := p.sightings[device.ID]
		seen := sighting{settled: device.Online, latest: device.Online, asked: previous.asked, untold: previous.untold}
		if previous.latest && !device.Online {
			seen.asked = power.latest(device.ID)
		}
		var body wording.Text
		switch {
		case !known:
		case previous.latest != device.Online:
			seen.settled = previous.settled
		case device.Online && !previous.settled:
			seen.untold = false
			if !previous.untold || !previous.asked.isRestart() {
				body = onlineBody
			}
		case !device.Online && (previous.settled || previous.untold):
			seen.untold = power.excuses(seen.asked, now)
			if !seen.untold && !device.KeyExpired {
				body = offlineBody
			}
		}
		if !body.IsEmpty() {
			alerts = append(alerts, alert{deviceID: device.ID, body: body})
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
	return alerts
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
		row, err := s.find(ctx, pending.deviceID)
		switch {
		case err == nil && row.AlertsEnabled:
			told = append(told, toldAlert{alert: pending, name: s.toCore(row).DisplayName(), character: row.Character})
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

func (told toldAlert) data() map[string]string {
	data := map[string]string{"deviceId": told.deviceID, "online": strconv.FormatBool(told.body == onlineBody)}
	if told.character != "" && told.character != noCharacter {
		data["character"] = told.character
	}
	return data
}

func alertMessage(told []toldAlert) core.Message {
	if len(told) == 1 {
		only := told[0]
		return core.Message{
			Title:           wording.AsIs(only.name),
			Body:            only.body,
			Category:        alertCategory,
			Key:             "device:" + only.deviceID,
			Urgent:          true,
			Data:            only.data(),
			ExcludeDeviceID: only.deviceID,
			OnlyPushed:      true,
		}
	}
	var parts []wording.Text
	for _, body := range []wording.Text{offlineBody, onlineBody} {
		var names []string
		for _, one := range told {
			if one.body == body {
				names = append(names, one.name)
			}
		}
		slices.Sort(names)
		if len(names) > 0 {
			parts = append(parts, wording.Say("%s: %s", body, strings.Join(names, ", ")))
		}
	}
	return core.Message{
		Title:      wording.Say("%d devices", len(told)),
		Body:       wording.Join(parts, "\n"),
		Category:   alertCategory,
		Key:        "devices",
		Urgent:     true,
		OnlyPushed: true,
	}
}
