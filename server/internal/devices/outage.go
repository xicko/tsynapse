package devices

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	outageKind  = "place-offline"
	outageAfter = 5 * time.Minute

	namedInOutage = 3
)

type crew []store.ListDevicesRow

type outage struct {
	since  time.Time
	crew   crew
	steady crew
}

func placeOf(row store.ListDevicesRow) uuid.UUID {
	if row.PlaceID == nil {
		return uuid.Nil
	}
	return *row.PlaceID
}

func (s *Service) crewsWithoutHub(rows []store.ListDevicesRow, now time.Time) map[uuid.UUID]crew {
	hubDevice := s.HubDevice()
	crews := map[uuid.UUID]crew{}
	var ofHub uuid.UUID
	for _, row := range rows {
		device := row.Device
		switch {
		case row.PlaceID == nil || isForgotten(device, now):
		case device.ID == hubDevice:
			ofHub = placeOf(row)
		case !device.Online && (device.LastSeenAt == nil || device.KeyExpired || s.power.excuses(s.power.latest(device.ID), now)):
		default:
			crews[placeOf(row)] = append(crews[placeOf(row)], row)
		}
	}
	delete(crews, ofHub)
	return crews
}

func (c crew) isOnline() bool {
	return slices.ContainsFunc(c, func(row store.ListDevicesRow) bool { return row.Device.Online })
}

func (c crew) leftLast() crew {
	var last time.Time
	for _, row := range c {
		if row.Device.LastSeenAt.After(last) {
			last = *row.Device.LastSeenAt
		}
	}
	return slices.DeleteFunc(slices.Clone(c), func(row store.ListDevicesRow) bool {
		return last.Sub(*row.Device.LastSeenAt) > outageWindow
	})
}

func (s *Service) outagesAmong(ctx context.Context, crews map[uuid.UUID]crew) (map[uuid.UUID]outage, error) {
	found := map[uuid.UUID]outage{}
	for placeID, there := range crews {
		if there.isOnline() {
			continue
		}
		left := there.leftLast()
		if len(left) < outageDevices {
			continue
		}
		steady, err := s.steadyIn(ctx, left)
		if err != nil {
			return nil, err
		}
		if len(steady) > 0 {
			found[placeID] = outage{since: *steady[0].Device.LastSeenAt, crew: left, steady: steady}
		}
	}
	return found, nil
}

func (s *Service) steadyIn(ctx context.Context, among crew) (crew, error) {
	var steady crew
	for _, row := range among {
		isSteady, err := s.shouldBeOn(ctx, row)
		if err != nil {
			return nil, err
		}
		if isSteady {
			steady = append(steady, row)
		}
	}
	return steady, nil
}

func (s *Service) lookAtOutages(ctx context.Context) ([]core.Finding, error) {
	if s.hubDevice.Load() == nil || s.hasJustReconnected() {
		return nil, core.ErrTooEarly
	}
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which places are offline: %w", err)
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the time zone of the owner: %w", err)
	}
	held, err := s.heldAlerts(ctx)
	if err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	crews := s.crewsWithoutHub(rows, now)
	found, err := s.outagesAmong(ctx, crews)
	if err != nil {
		return nil, err
	}
	var findings []core.Finding
	for placeID, there := range crews {
		name := there.placeName()
		finding := core.Finding{Subject: placeID.String(), Over: name + " is online again."}
		if stillOff := there.stillOff(held, goneAfter, now); len(stillOff) > 0 {
			finding.Over += " Still off: " + joinNames(stillOff.names()) + "."
		}
		if !there.isOnline() || len(there.stillOff(held, outageDoubt, now)) > 0 {
			finding.Keeps = 1
		}
		if outage, isOut := found[placeID]; isOut && now.Sub(outage.since) >= outageAfter {
			since, err := sayWhen(outage.since, now, settings.TimeZone)
			if err != nil {
				return nil, err
			}
			together := store.HoldAlertsOfPlaceParams{SeenAt: now, DeviceIds: outage.crew.ids(), ExpectedOn: outage.steady.ids()}
			if err := s.queries.HoldAlertsOfPlace(ctx, together); err != nil {
				return nil, fmt.Errorf("hold the alerts of a place that is offline: %w", err)
			}
			finding = aboutOutage(finding, name, since, outage.crew.names())
		}
		findings = append(findings, finding)
	}
	return findings, nil
}

func (c crew) stillOff(held heldAlerts, within time.Duration, now time.Time) crew {
	return slices.DeleteFunc(slices.Clone(c), func(row store.ListDevicesRow) bool {
		return row.Device.Online || !held.wentWithPlace(row.Device.ID, within, now)
	})
}

func (c crew) ids() []string {
	ids := make([]string, 0, len(c))
	for _, row := range c {
		ids = append(ids, row.Device.ID)
	}
	return ids
}

func (c crew) placeName() string {
	first := c[0]
	switch {
	case first.PlaceName != nil:
		return *first.PlaceName
	case first.PlaceIsHome:
		return "Home"
	}
	return "The network of " + c.names()[0]
}

func (c crew) names() []string {
	names := make([]string, 0, len(c))
	for _, row := range c {
		names = append(names, toCoreDevice(store.GetDeviceRow(row)).DisplayName())
	}
	return names
}

func aboutOutage(finding core.Finding, name, since string, devices []string) core.Finding {
	finding.Level, finding.Sure, finding.Urgent = 1, true, true
	finding.Title = fmt.Sprintf("%s: offline since %s", name, since)
	finding.Detail = "Its devices went offline within a few minutes, and no other one is online there."
	finding.Action = joinNames(devices) + " are gone. Look if the router there has power and internet."
	return finding
}

func sayWhen(at, now time.Time, timeZone string) (string, error) {
	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		return "", fmt.Errorf("load the time zone of the owner: %w", err)
	}
	at, now = at.In(zone), now.In(zone)
	layout := "15:04"
	if at.Format(time.DateOnly) != now.Format(time.DateOnly) {
		layout = "2 Jan 15:04"
	}
	if timeZone == "" {
		layout += " UTC"
	}
	return at.Format(layout), nil
}

func joinNames(names []string) string {
	if further := len(names) - namedInOutage; further > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(names[:namedInOutage], ", "), further)
	}
	if last := len(names) - 1; last > 0 {
		return strings.Join(names[:last], ", ") + " and " + names[last]
	}
	return strings.Join(names, "")
}
