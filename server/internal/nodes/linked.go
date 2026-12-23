package nodes

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) LinkedComputers(ctx context.Context) ([]core.LinkedComputer, error) {
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the computers with a node: %w", err)
	}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of computers: %w", err)
	}
	names := make(map[string]string, len(devices))
	for _, device := range devices {
		names[device.ID] = device.DisplayName()
	}
	linked := s.registry.NodeIDs()
	computers := make([]core.LinkedComputer, 0, len(rows))
	for _, row := range rows {
		computers = append(computers, core.LinkedComputer{
			DeviceID: row.ID,
			Name:     cmp.Or(names[row.ID], core.ShortName(row.Name)),
			Version:  row.Version,
			IsLinked: slices.Contains(linked, row.ID),
		})
	}
	return computers, nil
}
