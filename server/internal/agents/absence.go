package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	absenceGrace  = time.Minute
	withoutAgents = "agents can no longer be used on this computer"
)

type absences struct {
	mutex sync.Mutex
	since map[string]time.Time
}

func newAbsences() *absences {
	return &absences{since: map[string]time.Time{}}
}

func (a *absences) note(nodeID string, now time.Time) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if _, known := a.since[nodeID]; !known {
		a.since[nodeID] = now
	}
}

func (a *absences) forget(nodeID string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	delete(a.since, nodeID)
}

func (a *absences) before(limit time.Time) []string {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	var nodeIDs []string
	for nodeID, since := range a.since {
		if !since.After(limit) {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	return nodeIDs
}

func (s *Service) NodeChanged(_ context.Context, nodeID string, used []nodelink.Capability) {
	if slices.Contains(used, nodelink.CapabilityAgent) {
		s.absences.forget(nodeID)
		return
	}
	s.absences.note(nodeID, s.now())
}

func (s *Service) endAbandoned(ctx context.Context) error {
	var failures []error
	for _, nodeID := range s.absences.before(s.now().Add(-absenceGrace)) {
		if err := s.endOn(ctx, nodeID); err != nil {
			failures = append(failures, fmt.Errorf("end the agents of node %s: %w", nodeID, err))
			continue
		}
		if err := s.tellWithheld(ctx, nodeID); err != nil {
			failures = append(failures, err)
			continue
		}
		s.absences.forget(nodeID)
	}
	return errors.Join(failures...)
}

func (s *Service) endOn(ctx context.Context, nodeID string) error {
	sessions, err := s.queries.ListBusyAgentSessions(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("list busy agent sessions: %w", err)
	}
	for _, sessionID := range sessions {
		if err := s.endAbandonedSession(ctx, nodeID, sessionID); err != nil && !errors.Is(err, errUnknownSession) {
			return err
		}
	}
	return nil
}

func (s *Service) endAbandonedSession(ctx context.Context, nodeID string, sessionID uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	_, err = s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if isResting(made.session.State) || s.isLinked(nodeID) || isUnlaunched(made.session) {
			return nil
		}
		return made.end(ctx, stateFailed, withoutAgents)
	})
	return err
}
