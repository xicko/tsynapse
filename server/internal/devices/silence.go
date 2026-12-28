package devices

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	silenceKind    = "silent-phone"
	androidSystem  = "android"
	silentAfter    = 12 * time.Hour
	awakeFor       = 2 * time.Hour
	tailnetKind    = "tailnet"
	tailnetSubject = "tailnet"
	unseenAfter    = 10 * time.Minute
)

func (s *Service) lookAtSilence(ctx context.Context) ([]core.Finding, error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which phones report: %w", err)
	}
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, row := range rows {
		reports := strings.EqualFold(row.Device.Os, androidSystem) && row.FactAppVersion != nil && row.BatterySyncEnabled
		online := s.online.For(row.Device.ID, reports && row.Device.Online, now)
		if !reports || !row.Device.Online {
			continue
		}
		findings = append(findings, s.aboutSilence(toCoreDevice(store.GetDeviceRow(row)), online, now))
	}
	return findings, nil
}

func (s *Service) aboutSilence(device core.Device, online time.Duration, now time.Time) core.Finding {
	name := device.DisplayName()
	finding := core.Finding{DeviceID: device.ID, Over: wording.Say("%s reports to the hub again.", name)}
	heardAt := s.heard.from(device.ID)
	hasReported := !heardAt.IsZero()
	if !hasReported {
		finding.Keeps = 1
		heardAt = s.startedAt
	}
	silent := now.Sub(heardAt)
	if silent < silentAfter {
		return finding
	}
	finding.Keeps = 1
	if online < awakeFor {
		return finding
	}
	finding.Level = 1
	finding.Title = wording.Say("The app no longer runs on %s", name)
	finding.Detail = wording.Say("The phone is online, but it has not reported for %d hours. Its battery and its notifications do not arrive.", int(silent.Hours()))
	finding.Action = wording.Say("Open tsynapse there, and look under Settings > This phone > Background services. If the app was removed, turn off battery sync for this device.")
	return finding
}

func (s *Service) lookAtTailnet(context.Context) ([]core.Finding, error) {
	last := s.lastSync()
	finding := core.Finding{Subject: tailnetSubject, Over: wording.Say("The hub sees your tailnet again.")}
	if last.IsZero() {
		finding.Keeps = 1
		last = s.startedAt
	}
	if s.dependencies.Now().Sub(last) >= unseenAfter {
		finding.Level = 1
		finding.Title = wording.Say("The hub does not see your tailnet")
		finding.Detail = wording.Say("Tailscale on the hub does not answer or is not connected to its control server. Which devices are online is not known.")
		finding.Action = wording.Say("Run tailscale status on the computer of the hub. The log of the hub has the reason.")
	}
	return []core.Finding{finding}, nil
}

func (s *Service) lastSync() time.Time {
	if at := s.syncedAt.Load(); at != nil {
		return *at
	}
	return time.Time{}
}
