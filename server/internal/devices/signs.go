package devices

import (
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	awayAfter     = 3 * time.Minute
	unknownAfter  = 30 * time.Minute
	outageWindow  = 5 * time.Minute
	outageDevices = 2
)

type HomeState string

const (
	stateHome    HomeState = "home"
	stateAway    HomeState = "away"
	stateUnknown HomeState = "unknown"
)

type sign int

const (
	nothingHeard sign = iota
	seenAtHome
	seenElsewhere
	unclear
)

type signs map[string]lastSign

type lastSign struct {
	sign  sign
	since time.Time
}

func (l lastSign) isGone() bool {
	return l.sign == seenElsewhere || l.sign == unclear
}

func (s signs) next(phone store.ListWhereaboutsRow, all []store.ListWhereaboutsRow, isLocated bool, now time.Time) lastSign {
	previous, isKnown := s[phone.DeviceID]
	if !isKnown {
		previous = lastSign{since: now}
	}
	seen := lastSign{since: now}
	switch {
	case !phone.Online:
		if phone.LastSeenAt != nil {
			seen.since = *phone.LastSeenAt
		}
	case phone.IsHome:
		seen.sign = seenAtHome
	case phone.PlaceID == nil && !isLocated:
	default:
		seen.sign = seenElsewhere
		left := now
		if previous.isGone() {
			left = previous.since
		}
		if phone.HasHomeAddress || isOutage(all, phone.DeviceID, left) {
			seen = lastSign{sign: unclear, since: left}
		}
	}
	if seen.sign == previous.sign && isKnown {
		seen.since = previous.since
	}
	return seen
}

func isOutage(all []store.ListWhereaboutsRow, phoneID string, left time.Time) bool {
	vanished := 0
	for _, device := range all {
		if !device.IsHome || device.DeviceID == phoneID {
			continue
		}
		if device.Online {
			return false
		}
		if device.LastSeenAt != nil && left.Sub(*device.LastSeenAt).Abs() <= outageWindow {
			vanished++
		}
	}
	return vanished >= outageDevices
}

func (l lastSign) settle(previous store.DevicePresence, now time.Time) store.DevicePresence {
	wanted, wait := stateHome, time.Duration(0)
	switch l.sign {
	case nothingHeard:
		wanted, wait = stateUnknown, unknownAfter
	case seenElsewhere:
		wanted, wait = stateAway, awayAfter
	case unclear:
		wanted, wait = stateUnknown, awayAfter
	case seenAtHome:
	}
	settled := previous
	if previous.State != string(wanted) && now.Sub(l.since) >= wait {
		settled.State, settled.Since = string(wanted), l.since
	}
	return settled
}

func hasMoved(previous, current store.DevicePresence) bool {
	return previous.State != current.State &&
		(current.State == string(stateAway) || previous.State == string(stateAway) && current.State == string(stateHome))
}

func isCarriable(system string) bool {
	return isPhone(system) && !strings.EqualFold(system, "tvos")
}

func findCarried(phones []store.ListWhereaboutsRow, moved []string, carried string) string {
	candidates := slices.DeleteFunc(slices.Clone(phones), func(phone store.ListWhereaboutsRow) bool {
		return phone.Kind == string(nodelink.KindTablet)
	})
	isCandidate := func(deviceID string) bool {
		return slices.ContainsFunc(candidates, func(phone store.ListWhereaboutsRow) bool { return phone.DeviceID == deviceID })
	}
	moved = slices.DeleteFunc(slices.Clone(moved), func(deviceID string) bool { return !isCandidate(deviceID) })
	switch {
	case slices.Contains(moved, carried):
		return carried
	case len(moved) > 0:
		return moved[0]
	case carried == "" && len(candidates) == 1:
		return candidates[0].DeviceID
	default:
		return carried
	}
}
