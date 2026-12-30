package devices

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

type Onlooker struct {
	DeviceID    string     `json:"deviceId,omitempty" doc:"The device that it comes from. Missing when it is none of the devices. The device itself when it comes through a tunnel"`
	Name        string     `json:"name,omitempty" doc:"The name of that device, or the address when it is none of the devices. Missing when both are unknown"`
	Way         string     `json:"way" enum:"screen-sharing,vnc,remote-desktop,scrcpy"`
	OnlyWatches bool       `json:"onlyWatches,omitempty" doc:"True when it is known that it only watches"`
	Since       *time.Time `json:"since,omitempty" doc:"Missing when it began before the computer looked for the first time"`
}

func (s *Service) UseOnlookers(onlookers core.Onlookers) { s.onlookers = onlookers }

func (s *Service) onlookersOf(deviceID string) []Onlooker {
	if s.onlookers == nil {
		return nil
	}
	var found []Onlooker
	for _, one := range s.onlookers.Of(deviceID) {
		onlooker := Onlooker{DeviceID: one.DeviceID, Name: one.Name, Way: one.Way, OnlyWatches: one.OnlyWatches}
		if one.Address != "" {
			onlooker.Name = one.Address
		}
		if !one.BeganBefore {
			onlooker.Since = &one.Since
		}
		found = append(found, onlooker)
	}
	return found
}
