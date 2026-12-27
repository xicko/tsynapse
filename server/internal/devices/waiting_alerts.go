package devices

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const outageDoubt = 3 * time.Minute

type waitingAlert struct {
	alert
	since time.Time
}

func (s *Service) withoutOutages(ctx context.Context, alerts []alert) []alert {
	now := s.dependencies.Now()
	var left []alert
	for _, one := range alerts {
		_, isWaiting := s.waiting[one.deviceID]
		switch {
		case one.body == offlineBody:
			s.waiting[one.deviceID] = waitingAlert{alert: one, since: now}
		case isWaiting:
			delete(s.waiting, one.deviceID)
		default:
			left = append(left, one)
		}
	}
	if len(s.waiting) == 0 {
		return left
	}
	due, err := s.takeDue(ctx, now)
	if err != nil {
		s.dependencies.Logger.Warn("find out if a whole place is offline", "error", err)
		due = slices.Collect(maps.Values(s.waiting))
		clear(s.waiting)
	}
	for _, one := range due {
		left = append(left, one.alert)
	}
	return left
}

func (s *Service) takeDue(ctx context.Context, now time.Time) ([]waitingAlert, error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read where the devices are: %w", err)
	}
	crews := s.crewsWithoutHub(rows, now)
	outages, err := s.outagesAmong(ctx, crews, now)
	if err != nil {
		return nil, err
	}
	linked := s.dependencies.Nodes.NodeIDs()
	kept := map[string]waitingAlert{}
	var due []waitingAlert
	for _, row := range rows {
		one, isWaiting := s.waiting[row.Device.ID]
		if !isWaiting {
			continue
		}
		outage, isOut := outages[placeOf(row)]
		if isOut && now.Sub(outage.since) >= outageAfter {
			s.heldBack[row.Device.ID] = true
			continue
		}
		waits := isOut || row.Device.Online
		if !waits && now.Sub(one.since) < outageDoubt {
			if waits, err = s.mayGoOffline(ctx, crews[placeOf(row)], linked, now); err != nil {
				return nil, err
			}
		}
		if waits {
			kept[row.Device.ID] = one
		} else {
			due = append(due, one)
		}
	}
	s.waiting = kept
	return due, nil
}

func (s *Service) mayGoOffline(ctx context.Context, there crew, linked []string, now time.Time) (bool, error) {
	isProven := slices.ContainsFunc(there, func(row store.ListDevicesRow) bool { return slices.Contains(linked, row.Device.ID) })
	if isProven || !there.isOnline() {
		return false, nil
	}
	steady, err := s.steadyIn(ctx, slices.DeleteFunc(slices.Clone(there), func(row store.ListDevicesRow) bool {
		return !row.Device.Online && now.Sub(*row.Device.LastSeenAt) > outageWindow
	}))
	return len(steady) > 0, err
}
