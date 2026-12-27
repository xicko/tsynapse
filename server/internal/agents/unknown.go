package agents

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	unknownKind        = "agent-messages"
	unknownShownFor    = 7 * 24 * time.Hour
	unknownKeptFor     = 30 * 24 * time.Hour
	unknownKindsAtOnce = 10
	unknownKindsNamed  = 5
	unknownAtMost      = 1_000_000
	versionLimit       = 40
)

var messageKindPattern = regexp.MustCompile(`^[A-Za-z0-9_./:-]{1,100}$`)

func (c *change) countUnknown(ctx context.Context, told *nodelink.AgentUnknown) error {
	if told == nil {
		return nil
	}
	if err := c.queries.ForgetUnknownAgentMessages(ctx, c.now.Add(-unknownKeptFor)); err != nil {
		return fmt.Errorf("forget old unknown messages of agents: %w", err)
	}
	for _, kind := range told.Kinds[:min(len(told.Kinds), unknownKindsAtOnce)] {
		if !messageKindPattern.MatchString(kind.Name) || kind.Count < 1 {
			continue
		}
		err := c.queries.CountUnknownAgentMessages(ctx, store.CountUnknownAgentMessagesParams{
			NodeID: c.session.NodeID, Provider: c.session.Provider, Kind: kind.Name, Version: oneLine(told.Version, versionLimit),
			Count: min(kind.Count, unknownAtMost), Now: c.now,
		})
		if err != nil {
			return fmt.Errorf("count the unknown messages of an agent: %w", err)
		}
	}
	return nil
}

func (s *Service) learnKnown(ctx context.Context, nodeID string, told []nodelink.AgentKnown) error {
	known := map[string][]string{}
	for _, program := range told {
		known[program.Provider] = program.Kinds
	}
	s.known.Store(nodeID, known)
	for _, program := range told {
		err := s.queries.ForgetKnownAgentMessages(ctx, store.ForgetKnownAgentMessagesParams{
			NodeID: nodeID, Provider: program.Provider, Kinds: slices.Concat(program.Kinds, program.Settled),
		})
		if err != nil {
			return fmt.Errorf("forget the messages of agents that a node knows now: %w", err)
		}
	}
	return nil
}

func (s *Service) stillUnknown(nodeID, provider string, told *nodelink.AgentUnknown) *nodelink.AgentUnknown {
	stored, _ := s.known.Load(nodeID)
	known, isTold := stored.(map[string][]string)
	if told == nil || !isTold {
		return told
	}
	left := *told
	left.Kinds = slices.DeleteFunc(slices.Clone(told.Kinds), func(kind nodelink.AgentUnknownKind) bool {
		return slices.Contains(known[provider], kind.Name)
	})
	return &left
}

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: unknownKind, Label: wording.Say("An agent sends messages that tsynapse does not know"), Once: true, Look: s.lookAtUnknown},
	}
}

func (s *Service) lookAtUnknown(ctx context.Context) ([]core.Finding, error) {
	rows, err := s.queries.ListUnknownAgentMessages(ctx, s.now().Add(-unknownShownFor))
	if err != nil {
		return nil, fmt.Errorf("read the unknown messages of agents: %w", err)
	}
	var findings []core.Finding
	for _, ofProvider := range grouped(rows, func(row store.AgentUnknownMessage) string { return row.Provider }) {
		var computers []wording.Text
		for _, ofComputer := range grouped(ofProvider, func(row store.AgentUnknownMessage) string { return row.NodeID }) {
			computers = append(computers, aboutUnknown(s.computerInWords(ctx, ofComputer[0].NodeID), ofComputer))
		}
		findings = append(findings, core.Finding{
			Subject: ofProvider[0].Provider, Level: 1, Sure: true,
			Title:  wording.Say("%s sends messages tsynapse cannot read", nameOf(ofProvider[0].Provider)),
			Detail: wording.Say("Steps, limits or the end of a turn may be missing in its sessions. %s. Report these names to the project if tsynapse is the newest version already.", wording.Join(computers, ". ")),
			Action: wording.Say("Update tsynapse on the hub and on the computers. The agents go on working."),
		})
	}
	return findings, nil
}

func aboutUnknown(computer wording.Text, rows []store.AgentUnknownMessage) wording.Text {
	newest := slices.MaxFunc(rows, func(one, other store.AgentUnknownMessage) int { return one.LastAt.Compare(other.LastAt) })
	slices.SortStableFunc(rows, func(one, other store.AgentUnknownMessage) int { return cmp.Compare(other.Count, one.Count) })
	named := make([]wording.Text, 0, unknownKindsNamed+1)
	for _, row := range rows[:min(len(rows), unknownKindsNamed)] {
		named = append(named, wording.AsIs(fmt.Sprintf("%s (%d)", row.Kind, row.Count)))
	}
	if left := len(rows) - len(named); left > 0 {
		named = append(named, wording.Say("%d more", left))
	}
	if newest.Version != "" {
		return wording.Say("%s, version %s: %s", computer, newest.Version, wording.Join(named, ", "))
	}
	return wording.Say("%s: %s", computer, wording.Join(named, ", "))
}

func grouped(rows []store.AgentUnknownMessage, by func(row store.AgentUnknownMessage) string) [][]store.AgentUnknownMessage {
	var groups [][]store.AgentUnknownMessage
	for index, row := range rows {
		if index == 0 || by(rows[index-1]) != by(row) {
			groups = append(groups, nil)
		}
		groups[len(groups)-1] = append(groups[len(groups)-1], row)
	}
	return groups
}
