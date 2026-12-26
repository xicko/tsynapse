package devicetools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	listOpening = "The devices of the owner. Before you do something with a device, the owner is asked where it says ask, and not where it says allow."
	noDevices   = "The owner lets agents see no device."
	wakeTitle   = "Wake a device"
	seenLayout  = "2006-01-02 15:04 UTC"
)

func (s *Service) list(ctx context.Context, asked core.DeviceAsk) (core.DeviceAnswer, error) {
	known, err := s.known(ctx)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	if len(known) == 0 {
		return core.DeviceAnswer{Text: noDevices}, nil
	}
	computers, err := s.computers.UsedFor(ctx, nodelink.CapabilityFiles)
	if err != nil {
		return core.DeviceAnswer{}, fmt.Errorf("list who takes files for an agent: %w", err)
	}
	lines := []string{listOpening}
	for _, device := range known {
		lines = append(lines, "- "+describe(device, device.ID == asked.NodeID, takesFiles(device, computers)))
	}
	return core.DeviceAnswer{Text: strings.Join(lines, "\n")}, nil
}

func describe(device core.Device, isHere, takesFiles bool) string {
	parts := []string{presence(device)}
	if !device.BatteryAt.IsZero() {
		charge := fmt.Sprintf("battery %d %%", device.Battery)
		if device.Charging {
			charge += " and charging"
		}
		parts = append(parts, charge)
	}
	switch {
	case isHere:
		parts = append(parts, "you run on it")
	case takesFiles:
		parts = append(parts, "takes files")
	}
	use := core.AgentsAsk
	if device.AgentUse == core.AgentsAllow {
		use = core.AgentsAllow
	}
	return titled(device) + ": " + strings.Join(append(parts, use), ", ")
}

func presence(device core.Device) string {
	switch {
	case device.Online:
		return "on"
	case device.LastSeenAt.IsZero():
		return "off"
	default:
		return "off, last seen " + device.LastSeenAt.UTC().Format(seenLayout)
	}
}

func titled(device core.Device) string {
	title := core.ShortName(device.Name)
	if own := device.DisplayName(); !strings.EqualFold(own, title) {
		title += fmt.Sprintf(" %q", own)
	}
	if device.OS != "" {
		title += " (" + device.OS + ")"
	}
	return title
}

func (s *Service) wake(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceWakeAsk) (core.DeviceAnswer, error) {
	device, err := s.named(ctx, wanted.Device)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	name := core.ShortName(device.Name)
	if device.Online {
		return core.DeviceAnswer{Text: name + " is on already."}, nil
	}
	if err := s.hands.WhyNotWake(ctx, device.ID); err != nil {
		return core.DeviceAnswer{}, err
	}
	question := nodelink.AgentCrewQuestion{Title: wakeTitle, Text: "device: " + titled(device)}
	if !mayGoOn(device, asked, question) {
		return core.DeviceAnswer{Question: &question}, nil
	}
	if err := s.hands.WakeForAgent(ctx, device.ID); err != nil {
		return core.DeviceAnswer{}, err
	}
	return s.awaitDevice(ctx, device.ID, name)
}

func (s *Service) awaitDevice(ctx context.Context, deviceID, name string) (core.DeviceAnswer, error) {
	ctx, cancel := context.WithTimeout(ctx, s.pace.giveUp)
	defer cancel()
	ticker := time.NewTicker(s.pace.lookAgain)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return core.DeviceAnswer{Text: "The signal to wake " + name + " was sent, but it is not on yet. It can take some minutes. Look at list_devices."}, nil
		case <-ticker.C:
			if device, err := s.devices.Find(ctx, deviceID); err == nil && device.Online {
				return core.DeviceAnswer{Text: name + " is on now."}, nil
			}
		}
	}
}
