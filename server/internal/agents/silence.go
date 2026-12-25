package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	silenceInterval = 30 * time.Second
	quietAfter      = 20 * time.Minute
	awayAfter       = 5 * time.Minute
	missedLooks     = 4 * silenceInterval
)

type presence struct {
	linked bool
	since  time.Time
	seen   time.Time
}

type presences struct {
	mutex  sync.Mutex
	nodes  map[string]presence
	looked time.Time
}

func (p *presences) look(nodeIDs, linked, paused []string, now time.Time) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if now.Sub(p.looked) > missedLooks {
		p.nodes = nil
	}
	p.looked = now
	seen := make(map[string]presence, len(nodeIDs))
	for _, nodeID := range nodeIDs {
		current, known := p.nodes[nodeID]
		if isLinked := slices.Contains(linked, nodeID); !known || current.linked != isLinked {
			current = presence{linked: isLinked, since: now, seen: current.seen}
		}
		if current.linked {
			current.seen = now
			if slices.Contains(paused, nodeID) {
				current.since = now
			}
		}
		seen[nodeID] = current
	}
	p.nodes = seen
}

func (p *presences) of(nodeID string) presence {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.nodes[nodeID]
}

func (p *presences) lastSeen(nodeID string) time.Time {
	return p.of(nodeID).seen
}

type silence struct {
	away  bool
	since time.Time
}

func (p *presences) silenceOf(session store.AgentSession, now time.Time) (silence, bool) {
	node := p.of(session.NodeID)
	if isHeld(session, now) || isUnlaunched(session) {
		return silence{}, false
	}
	if !node.linked {
		return silence{away: true, since: node.since}, !session.ToldAway && now.Sub(node.since) >= awayAfter
	}
	heard := session.UpdatedAt
	if node.since.After(heard) {
		heard = node.since
	}
	if session.Continues == continuesLimit && session.ContinueAt.After(heard) {
		heard = *session.ContinueAt
	}
	return silence{since: heard}, session.QuietSince == nil && now.Sub(heard) >= quietAfter
}

func (s *Service) UsePauses(pauses core.Pauses) {
	s.pauses = pauses
}

func (s *Service) pausedNodes(ctx context.Context) []string {
	if s.pauses == nil {
		return nil
	}
	paused, err := s.pauses.PausedNodes(ctx)
	if err != nil {
		s.logger.Error("find the computers whose agents are paused", "error", err)
	}
	return paused
}

func (s *Service) tellOfSilence(ctx context.Context) error {
	sessions, err := s.queries.ListWorkingAgentSessions(ctx)
	if err != nil {
		return fmt.Errorf("list working agent sessions: %w", err)
	}
	nodeIDs := make([]string, 0, len(sessions))
	for _, session := range sessions {
		nodeIDs = append(nodeIDs, session.NodeID)
	}
	now := s.now().Round(0)
	s.presences.look(nodeIDs, s.nodes.WithCapability(nodelink.CapabilityAgent), s.pausedNodes(ctx), now)
	var failures []error
	for _, session := range sessions {
		if _, silent := s.presences.silenceOf(session, now); !silent {
			continue
		}
		if err := s.noteSilence(ctx, session.ID, now); err != nil {
			failures = append(failures, fmt.Errorf("tell of silent session %s: %w", session.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) noteSilence(ctx context.Context, sessionID uuid.UUID, now time.Time) error {
	var noted, told *silence
	session, err := s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		before := made.session
		found, silent := s.presences.silenceOf(before, now)
		if !silent || (before.State != stateStarting && before.State != stateWorking) {
			return nil
		}
		note := store.NoteAgentSilenceParams{
			ID:         sessionID,
			QuietSince: &found.since,
			ToldQuiet:  true,
			ToldAway:   before.ToldAway,
		}
		if found.away {
			note.QuietSince, note.ToldQuiet, note.ToldAway = before.QuietSince, before.ToldQuiet, true
		}
		if err := made.queries.NoteAgentSilence(ctx, note); err != nil {
			return fmt.Errorf("note a silence: %w", err)
		}
		noted = &found
		if found.away || !before.ToldQuiet {
			told = &found
		}
		return nil
	})
	if err != nil || noted == nil {
		return err
	}
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	if told != nil {
		s.pushSilence(ctx, session, *told)
	}
	return nil
}
