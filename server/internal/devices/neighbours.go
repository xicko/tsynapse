package devices

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	foundByNeighbour = "neighbour"

	neighbourInterval = 10 * time.Minute
	neighbourTimeout  = 30 * time.Second
	neighbourRest     = time.Hour
	neighbourLasts    = 24 * time.Hour
)

func (s *Service) followNeighbours(ctx context.Context) {
	ticker := time.NewTicker(neighbourInterval)
	defer ticker.Stop()
	asked := map[string]time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.askNeighbours(ctx, asked); err != nil && ctx.Err() == nil {
				s.dependencies.Logger.Warn("look for network cards of other computers", "error", err)
			}
		}
	}
}

func (s *Service) askNeighbours(ctx context.Context, asked map[string]time.Time) error {
	nodeIDs := s.trustedNeighbours()
	if len(nodeIDs) == 0 {
		return nil
	}
	devices, err := s.queries.ListDevices(ctx)
	if err != nil {
		return fmt.Errorf("list devices: %w", err)
	}
	cards, err := s.queries.ListCards(ctx, "")
	if err != nil {
		return fmt.Errorf("list the network cards: %w", err)
	}
	now := s.dependencies.Now()
	for _, row := range devices {
		if !s.needsNeighbour(row, cards, now) || now.Sub(asked[row.Device.ID]).Abs() < neighbourRest {
			continue
		}
		asked[row.Device.ID] = now
		card, found := s.askForCard(ctx, row.Device, nodeIDs)
		if !found || belongsToAnother(card, cards, row.Device.ID) {
			continue
		}
		if err := s.keepCards(ctx, row.Device.ID, []store.DeviceCard{card}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) trustedNeighbours() []string {
	var trusted []string
	for _, capability := range []nodelink.Capability{nodelink.CapabilityADB, nodelink.CapabilityTerminal, nodelink.CapabilityAgent} {
		trusted = append(trusted, s.dependencies.Nodes.WithCapability(capability)...)
	}
	able := slices.Sorted(slices.Values(s.dependencies.Nodes.WithCapability(nodelink.CapabilityWake)))
	return slices.DeleteFunc(able, func(nodeID string) bool { return !slices.Contains(trusted, nodeID) })
}

func (s *Service) needsNeighbour(row store.ListDevicesRow, cards []store.DeviceCard, now time.Time) bool {
	isComputer := slices.ContainsFunc([]string{"windows", "macos", "linux"}, func(system string) bool {
		return strings.EqualFold(system, row.Device.Os)
	})
	if !isComputer || !row.Device.Online || len(row.MacAddress) > 0 || s.dependencies.BelongsToOther(row.Device.OwnerLogin) {
		return false
	}
	return !slices.ContainsFunc(cards, func(card store.DeviceCard) bool {
		return card.DeviceID == row.Device.ID && (card.Source == foundByComputer || now.Sub(card.LastSeenAt).Abs() < neighbourLasts)
	})
}

func belongsToAnother(card store.DeviceCard, cards []store.DeviceCard, deviceID string) bool {
	return slices.ContainsFunc(cards, func(known store.DeviceCard) bool {
		return known.DeviceID != deviceID && slices.Equal(known.MacAddress, card.MacAddress)
	})
}

func (s *Service) askForCard(ctx context.Context, device store.Device, nodeIDs []string) (store.DeviceCard, bool) {
	for _, nodeID := range nodeIDs {
		if nodeID == device.ID {
			continue
		}
		calling, cancel := context.WithTimeout(ctx, neighbourTimeout)
		var answer nodelink.WakeFound
		err := s.dependencies.Nodes.Call(calling, nodeID, nodelink.MethodWakeNeighbour, nodelink.WakeLook{Address: mainAddress(device.Addresses)}, &answer)
		cancel()
		if err != nil {
			s.dependencies.Logger.Debug("ask a neighbour for a network card", "device", device.ID, "node", nodeID, "error", err)
			continue
		}
		if answer.Card == nil {
			continue
		}
		if usable := usableCards([]nodelink.WakeCard{*answer.Card}, foundByNeighbour); len(usable) > 0 {
			return usable[0], true
		}
	}
	return store.DeviceCard{}, false
}
