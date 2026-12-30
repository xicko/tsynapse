package devices

import (
	"context"
	"fmt"
	"net"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

func (s *Service) takeOver(ctx context.Context, queries *store.Queries, deviceID string, found []store.DeviceCard) error {
	var own []net.HardwareAddr
	for _, card := range found {
		if card.Source == foundByComputer {
			own = append(own, card.MacAddress)
		}
	}
	if len(own) == 0 {
		return nil
	}
	earlier, err := queries.ListEarlierInstallations(ctx, store.ListEarlierInstallationsParams{DeviceID: deviceID, MacAddresses: own})
	if err != nil {
		return fmt.Errorf("look for the same computer under an earlier id: %w", err)
	}
	if len(earlier) != 1 {
		return nil
	}
	taken, err := queries.TakeOverConfig(ctx, store.TakeOverConfigParams{DeviceID: deviceID, EarlierID: earlier[0]})
	if err != nil {
		return fmt.Errorf("take over the settings of the same computer: %w", err)
	}
	if taken > 0 {
		s.dependencies.Logger.Info("a computer that was installed anew has its settings again", "device", deviceID, "before", earlier[0])
	}
	return nil
}
