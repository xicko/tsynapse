package devices

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	keyKind         = "key"
	day             = 24 * time.Hour
	expiredLevel    = 4
	expiredInterest = 14 * day
	unusedAfter     = 30 * day
	machinesPage    = "the Machines page of the Tailscale admin console"
)

var keyWarnings = []time.Duration{14 * day, 3 * day, day}

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: keyKind, Label: "A Tailscale key expires", Once: true, Look: s.lookAtKeys},
	}
}

func (s *Service) lookAtKeys(ctx context.Context) ([]core.Finding, error) {
	hub := s.hubDevice.Load()
	if hub == nil {
		return nil, core.ErrTooEarly
	}
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read when the keys expire: %w", err)
	}
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, row := range rows {
		if isForgotten(row.Device, now) {
			continue
		}
		name := toCoreDevice(store.GetDeviceRow(row)).DisplayName()
		findings = append(findings, aboutKey(row.Device, name, row.Device.ID == *hub, now))
	}
	return findings, nil
}

func isForgotten(device store.Device, now time.Time) bool {
	isUnused := !device.Online && device.LastSeenAt != nil && now.Sub(*device.LastSeenAt) > unusedAfter
	return isUnused || device.KeyExpired && device.KeyExpiresAt != nil && now.Sub(*device.KeyExpiresAt) > expiredInterest
}

func aboutKey(device store.Device, name string, isHub bool, now time.Time) core.Finding {
	finding := core.Finding{
		DeviceID: device.ID,
		Level:    keyLevel(device, now),
		Urgent:   isHub,
		Title:    fmt.Sprintf("%s: its Tailscale key has expired", name),
		Detail:   "It is no longer on the tailnet, so the hub and your devices do not reach it.",
		Action:   "Sign in to Tailscale there again.",
		Over:     fmt.Sprintf("The Tailscale key of %s is in order again.", name),
	}
	if finding.Level == 0 || finding.Level == expiredLevel {
		return finding
	}
	left := inDays(device.KeyExpiresAt.Sub(now))
	finding.Title = fmt.Sprintf("%s: its Tailscale key expires in %s", name, left)
	finding.Detail = "Then it leaves the tailnet, and the hub and your devices no longer reach it."
	finding.Action = "Sign in to Tailscale there again, or turn off key expiry for it on " + machinesPage + "."
	if isHub {
		finding.Title = fmt.Sprintf("The hub stops in %s, its Tailscale key expires", left)
		finding.Detail = "Then no phone and no computer reaches the hub, and it cannot send a message about it."
		finding.Action = fmt.Sprintf("Sign in to Tailscale again on %s, or turn off key expiry for it on %s.", name, machinesPage)
	}
	return finding
}

func keyLevel(device store.Device, now time.Time) int {
	if device.KeyExpired {
		return expiredLevel
	}
	if device.KeyExpiresAt == nil {
		return 0
	}
	level := 0
	for _, warning := range keyWarnings {
		if device.KeyExpiresAt.Sub(now) <= warning {
			level++
		}
	}
	return level
}

func inDays(left time.Duration) string {
	days := int(math.Ceil(left.Hours() / 24))
	if days <= 1 {
		return "less than a day"
	}
	return fmt.Sprintf("%d days", days)
}
