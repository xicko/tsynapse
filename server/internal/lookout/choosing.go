package lookout

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/lookout/store"
)

const (
	nobodyIsAlwaysOn = "No other computer of yours is always on. Choose one yourself."
	isNotConnected   = "It is not connected to the hub now."
	isTooOld         = "The tsyn there is too old for this. It works after its next update."
)

type computer struct {
	core.Device

	isAlwaysOn  bool
	isBesideHub bool
}

func (s *Service) choose(ctx context.Context, row store.Lookout) (deviceID, problem string, err error) {
	if row.ChosenID != nil {
		return *row.ChosenID, s.whyNotNow(*row.ChosenID), nil
	}
	if known := valueOf(row.EntrustedID); known != "" && s.isWorthWaiting(known) {
		return known, s.whyNotNow(known), nil
	}
	computers, err := s.computers(ctx)
	if err != nil {
		return "", "", err
	}
	for _, one := range computers {
		if one.isAlwaysOn && one.OwnerLogin != "" && !one.BelongsToOther && !s.isUnable(one.ID) {
			return one.ID, "", nil
		}
	}
	return "", nobodyIsAlwaysOn, nil
}

func (s *Service) whyNotNow(deviceID string) string {
	switch {
	case !s.isLinked(deviceID):
		return isNotConnected
	case s.isUnable(deviceID):
		return isTooOld
	}
	return ""
}

func (s *Service) isUnable(deviceID string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.unable[deviceID]
}

func (s *Service) isWorthWaiting(deviceID string) bool {
	if s.isUnable(deviceID) {
		return false
	}
	isLinked := s.isLinked(deviceID)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.missing.For(deviceID, !isLinked, s.dependencies.Now()) < waitsFor
}

func (s *Service) computers(ctx context.Context) ([]computer, error) {
	hub := s.dependencies.Places.HubDevice()
	if hub == "" {
		return nil, core.ErrTooEarly
	}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the computers that can watch over the hub: %w", err)
	}
	beside, err := s.dependencies.Places.Beside(ctx, hub)
	if err != nil {
		return nil, err
	}
	linked := s.dependencies.Nodes.NodeIDs()
	found := []computer{}
	for _, device := range devices {
		if device.ID == hub || !slices.Contains(linked, device.ID) {
			continue
		}
		isAlwaysOn, err := s.steady.IsAlwaysOn(ctx, device.ID)
		if err != nil {
			return nil, err
		}
		found = append(found, computer{Device: device, isAlwaysOn: isAlwaysOn, isBesideHub: slices.Contains(beside, device.ID)})
	}
	slices.SortFunc(found, func(one, other computer) int {
		return cmp.Or(compareBool(one.isBesideHub, other.isBesideHub), cmp.Compare(one.ID, other.ID))
	})
	return found, nil
}

func compareBool(one, other bool) int {
	switch {
	case one == other:
		return 0
	case other:
		return -1
	}
	return 1
}
