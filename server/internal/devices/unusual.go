package devices

import (
	"context"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

func (s *Service) noteUnusual(ctx context.Context) error {
	devices, err := s.queries.ListNames(ctx)
	if err != nil {
		return fmt.Errorf("read the names of all devices so far: %w", err)
	}
	if found := unusualAmong(devices); len(found) > 0 && !s.dependencies.Security.Note(ctx, found...) {
		return nil
	}
	if err := s.queries.MarkNamesNoted(ctx); err != nil {
		return fmt.Errorf("remember which names are noted: %w", err)
	}
	return nil
}

func unusualAmong(devices []store.ListNamesRow) []core.SecurityEvent {
	holders := make(map[string]store.ListNamesRow, len(devices))
	for _, device := range devices {
		if device.NotedName != nil {
			holders[*device.NotedName] = device
		}
	}
	if len(holders) == 0 {
		return nil
	}
	var found []core.SecurityEvent
	for _, device := range devices {
		isKnown := device.NotedName != nil
		if isKnown && *device.NotedName == device.Name {
			continue
		}
		event := core.SecurityEvent{Kind: core.NewDevice, DeviceID: device.ID, DeviceName: core.ShortName(device.Name)}
		holder, isTaken := holders[device.Name]
		if isTaken && isUnique(device.Name) {
			event.Kind, event.OtherDeviceID = core.MovedName, holder.ID
			if holder.IsPresent {
				event.OtherName = core.ShortName(holder.Name)
			}
		} else if isKnown {
			continue
		}
		found = append(found, event)
	}
	return found
}

func isUnique(name string) bool {
	return strings.Contains(name, ".")
}
