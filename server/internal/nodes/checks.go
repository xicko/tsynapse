package nodes

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	unlinkedKind  = "node-link"
	unlinkedAfter = 30 * time.Minute
)

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: unlinkedKind, Label: "tsynapse does not run on a computer", Look: s.lookAtLinks},
	}
}

func (s *Service) lookAtLinks(ctx context.Context) ([]core.Finding, error) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which computers are online: %w", err)
	}
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which computers have a node: %w", err)
	}
	linked := s.registry.NodeIDs()
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, row := range rows {
		index := slices.IndexFunc(devices, func(device core.Device) bool { return device.ID == row.ID })
		isOnline := index >= 0 && devices[index].Online
		isLinked := slices.Contains(linked, row.ID)
		unlinked := s.unlinked.For(row.ID, isOnline && !isLinked, now)
		if isLinked || isOnline {
			name := core.ShortName(row.Name)
			if index >= 0 {
				name = devices[index].DisplayName()
			}
			findings = append(findings, aboutLink(row.ID, name, isLinked, unlinked))
		}
	}
	return findings, nil
}

func aboutLink(nodeID, name string, isLinked bool, unlinked time.Duration) core.Finding {
	finding := core.Finding{DeviceID: nodeID, Over: fmt.Sprintf("tsynapse runs on %s again.", name)}
	if isLinked {
		return finding
	}
	finding.Keeps = 1
	if unlinked < unlinkedAfter {
		return finding
	}
	finding.Level = 1
	finding.Title = fmt.Sprintf("%s is on, but tsynapse does not run there", name)
	finding.Detail = "Its terminal, agents, files and notifications do not work, and it cannot wake others."
	finding.Action = "Open tsynapse on that computer, or run the command for adding a computer there again. If it should not be connected any more, remove it under Computers."
	return finding
}
