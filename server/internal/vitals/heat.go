package vitals

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	heatKind = "computer-heat"

	hotFor        = 10 * time.Minute
	enoughMoments = 8

	usualLimit  = 100
	limitOfMacs = 110
	macOS       = "macOS"

	littleToDo   = 30
	warmAtRestBy = 15
	cooledBy     = 10
)

type moment struct {
	at        time.Time
	celsius   float64
	limit     float64
	processor float64
}

type warmth struct {
	moments   int
	celsius   float64
	limit     float64
	processor float64
}

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: heatKind, Label: wording.Say("A computer is too hot"), Once: true, Look: s.lookAtHeat},
		{Kind: notBackKind, Label: wording.Say("Something did not start again after a restart"), Once: true, Look: s.lookWhatIsMissing},
	}
}

func (s *Service) feel(deviceID string, minute time.Time, read ComputerVitals) {
	if read.Temperature == nil {
		return
	}
	felt := moment{at: minute, celsius: read.Temperature.Celsius, processor: wholePercent}
	if read.Temperature.LimitCelsius != nil {
		felt.limit = *read.Temperature.LimitCelsius
	}
	if read.Processor != nil {
		felt.processor = read.Processor.Percent
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.moments[deviceID] = append(lately(s.moments[deviceID], minute), felt)
}

func lately(moments []moment, now time.Time) []moment {
	return slices.DeleteFunc(moments, func(one moment) bool { return now.Sub(one.at) >= hotFor })
}

func (s *Service) lookAtHeat(ctx context.Context) ([]core.Finding, error) {
	now := s.now()
	if now.Sub(s.startedAt) < hotFor {
		return nil, core.ErrTooEarly
	}
	devices, err := s.devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of the computers: %w", err)
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var findings []core.Finding
	for _, device := range devices {
		s.moments[device.ID] = lately(s.moments[device.ID], now)
		if len(s.moments[device.ID]) == 0 {
			delete(s.moments, device.ID)
			continue
		}
		findings = append(findings, aboutHeat(device, meanOf(s.moments[device.ID])))
	}
	return findings, nil
}

func meanOf(moments []moment) warmth {
	mean := warmth{moments: len(moments), limit: moments[len(moments)-1].limit}
	for _, one := range moments {
		mean.celsius += one.celsius / float64(len(moments))
		mean.processor += one.processor / float64(len(moments))
	}
	return mean
}

func (w warmth) isAbove(limit float64) bool {
	return w.celsius >= limit || (w.celsius >= limit-warmAtRestBy && w.processor < littleToDo)
}

func aboutHeat(device core.Device, felt warmth) core.Finding {
	if felt.limit == 0 {
		felt.limit = usualLimit
		if device.OS == macOS {
			felt.limit = limitOfMacs
		}
	}
	name := device.DisplayName()
	finding := core.Finding{DeviceID: device.ID, Over: wording.Say("%s has cooled down.", name)}
	if felt.moments < enoughMoments || felt.isAbove(felt.limit-cooledBy) {
		finding.Keeps = 1
	}
	if felt.moments < enoughMoments || !felt.isAbove(felt.limit) {
		return finding
	}
	finding.Level = 1
	finding.Title = wording.Say("%s is too hot: %.0f °C", name, felt.celsius)
	finding.Detail = wording.Say("Its processor has been that hot for 10 minutes. It works more slowly then, and it can switch itself off.")
	if felt.celsius < felt.limit {
		finding.Detail = wording.Say("Its processor has been that hot for 10 minutes although it had little to do.")
	}
	finding.Action = wording.Say("Check whether its fans turn and are free of dust, and whether air can reach it.")
	return finding
}
