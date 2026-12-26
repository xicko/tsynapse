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
		{Kind: diskKind, Label: "The disk of a computer is full", Look: s.lookAtDisks},
	}
}

type computer struct {
	id, name           string
	isOnline, isLinked bool
}

func (s *Service) computers(ctx context.Context) ([]computer, error) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which computers are online: %w", err)
	}
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which computers have a node: %w", err)
	}
	linked := s.registry.NodeIDs()
	found := make([]computer, 0, len(rows))
	for _, row := range rows {
		one := computer{id: row.ID, name: core.ShortName(row.Name), isLinked: slices.Contains(linked, row.ID)}
		index := slices.IndexFunc(devices, func(device core.Device) bool { return device.ID == row.ID })
		if index >= 0 {
			one.name = devices[index].DisplayName()
			one.isOnline = devices[index].Online
		}
		found = append(found, one)
	}
	return found, nil
}

func (s *Service) lookAtLinks(ctx context.Context) ([]core.Finding, error) {
	computers, err := s.computers(ctx)
	if err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, one := range computers {
		unlinked := s.unlinked.For(one.id, one.isOnline && !one.isLinked, now)
		if one.isLinked || one.isOnline {
			findings = append(findings, aboutLink(one.id, one.name, one.isLinked, unlinked))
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
