package devices

import (
	"context"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

func (s *Service) unusual(ctx context.Context, observed []store.Device) ([]core.SecurityEvent, error) {
	known, err := s.queries.ListKnownNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of all devices so far: %w", err)
	}
	return unusualAmong(observed, known), nil
}

func unusualAmong(observed []store.Device, known []store.ListKnownNamesRow) []core.SecurityEvent {
	if len(known) == 0 {
		return nil
	}
	names := make(map[string]string, len(known))
	holders := make(map[string]string, len(known))
	for _, device := range known {
		names[device.ID] = device.Name
		holders[device.Name] = device.ID
	}
	present := make(map[string]string, len(observed))
	for _, device := range observed {
		present[device.ID] = device.Name
	}
	var found []core.SecurityEvent
	for _, device := range observed {
		before, isKnown := names[device.ID]
		if isKnown && before == device.Name {
			continue
		}
		event := core.SecurityEvent{Kind: core.NewDevice, DeviceID: device.ID, DeviceName: core.ShortName(device.Name)}
		holder, isTaken := holders[device.Name]
		if isTaken && isUnique(device.Name) {
			event.Kind, event.OtherDeviceID = core.MovedName, holder
			event.OtherName = core.ShortName(present[holder])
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
