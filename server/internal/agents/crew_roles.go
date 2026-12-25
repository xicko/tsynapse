package agents

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const openAtRestFor = 2 * time.Hour

func (s *Service) roleAtStart(ctx context.Context, session store.AgentSession) string {
	taken, err := s.seatFor(ctx, session)
	if err != nil {
		s.logger.Error("read what an agent is in its project", "session", session.ID, "error", err)
		return nodelink.CrewNone
	}
	s.crew.told(session.ID, toldRole{run: session.Run, role: taken.role})
	return taken.role
}

func (s *Service) tellRoles(ctx context.Context) error {
	rows, err := s.queries.ListAgentCrewRoles(ctx, s.now().Add(-openAtRestFor))
	if err != nil {
		return fmt.Errorf("list what agents are in their projects: %w", err)
	}
	running := map[uuid.UUID]bool{}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, row := range rows {
		session := row.AgentSession
		running[session.ID] = true
		role := toldRole{run: session.Run, role: crewRole(session, row.ProjectKind, row.IsLed, row.Leads)}
		if s.crew.knows(session.ID, role) || !s.isLinked(session.NodeID) {
			continue
		}
		group.Go(func() error {
			err := s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentCrewRole, nodelink.AgentCrewRole{SessionID: session.ID.String(), Run: role.run, Role: role.role}, nil)
			if !isAway(err) {
				s.crew.told(session.ID, role)
			}
			return nil
		})
	}
	s.crew.keepRoles(func(sessionID uuid.UUID) bool { return running[sessionID] })
	return group.Wait()
}
