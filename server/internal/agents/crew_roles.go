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

func (s *Service) roleAtStart(ctx context.Context, session store.AgentSession) toldRole {
	none := toldRole{run: session.Run, role: nodelink.CrewNone}
	taken, err := s.seatFor(ctx, session)
	if err != nil {
		s.logger.Error("read what an agent is in its project", "session", session.ID, "error", err)
		return none
	}
	arePhones, err := s.arePhones(ctx)
	if err != nil {
		s.logger.Error("read whether agents may use a phone", "session", session.ID, "error", err)
		return none
	}
	given := toldRole{run: session.Run, role: taken.role, phones: (arePhones || s.simulatesOn(session.NodeID)) && mayUsePhones(session), devices: s.mayUseDevices(session)}
	s.crew.told(session.ID, given)
	return given
}

func (s *Service) tellRoles(ctx context.Context) error {
	rows, err := s.queries.ListAgentCrewRoles(ctx, s.now().Add(-openAtRestFor))
	if err != nil {
		return fmt.Errorf("list what agents are in their projects: %w", err)
	}
	arePhones, err := s.arePhones(ctx)
	if err != nil {
		return err
	}
	running := map[uuid.UUID]bool{}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, row := range rows {
		session := row.AgentSession
		running[session.ID] = true
		role := toldRole{
			run: session.Run, role: crewRole(session, row.ProjectKind, row.IsLed, row.Leads), phones: (arePhones || s.simulatesOn(session.NodeID)) && mayUsePhones(session), devices: s.mayUseDevices(session),
		}
		if s.crew.knows(session.ID, role) || !s.isLinked(session.NodeID) {
			continue
		}
		told := nodelink.AgentCrewRole{SessionID: session.ID.String(), Run: role.run, Role: role.role, Phones: role.phones, Devices: role.devices}
		group.Go(func() error {
			err := s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentCrewRole, told, nil)
			if !isAway(err) {
				s.crew.told(session.ID, role)
			}
			return nil
		})
	}
	s.crew.keepRoles(func(sessionID uuid.UUID) bool { return running[sessionID] })
	return group.Wait()
}
