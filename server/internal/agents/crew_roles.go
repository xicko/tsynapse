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

type openTools struct {
	phones        bool
	notifications bool
	suggestions   bool
}

func (s *Service) openTools(ctx context.Context) (openTools, error) {
	arePhones, err := s.arePhones(ctx)
	if err != nil {
		return openTools{}, err
	}
	areReadable, err := s.areNotificationsReadable(ctx)
	return openTools{phones: arePhones, notifications: areReadable, suggestions: s.agentsSuggest(ctx)}, err
}

func (s *Service) toldTo(session store.AgentSession, role string, open openTools) toldRole {
	return toldRole{
		run: session.Run, role: role,
		phones:        (open.phones || s.simulatesOn(session.NodeID)) && mayUsePhones(session),
		devices:       s.mayUseDevices(session),
		notifications: open.notifications && mayReadNotifications(session),
		suggests:      open.suggestions && isReadByOwner(session, role),
	}
}

func (s *Service) roleAtStart(ctx context.Context, session store.AgentSession) toldRole {
	none := toldRole{run: session.Run, role: nodelink.CrewNone}
	taken, err := s.seatFor(ctx, session)
	if err != nil {
		s.logger.Error("read what an agent is in its project", "session", session.ID, "error", err)
		return none
	}
	open, err := s.openTools(ctx)
	if err != nil {
		s.logger.Error("read which tools agents may use", "session", session.ID, "error", err)
		return none
	}
	given := s.toldTo(session, taken.role, open)
	s.crew.told(session.ID, given)
	return given
}

func (s *Service) tellRoles(ctx context.Context) error {
	rows, err := s.queries.ListAgentCrewRoles(ctx, s.now().Add(-openAtRestFor))
	if err != nil {
		return fmt.Errorf("list what agents are in their projects: %w", err)
	}
	open, err := s.openTools(ctx)
	if err != nil {
		return err
	}
	running := map[uuid.UUID]bool{}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, row := range rows {
		session := row.AgentSession
		running[session.ID] = true
		role := s.toldTo(session, crewRole(session, row.ProjectKind, row.IsLed, row.Leads), open)
		if s.crew.knows(session.ID, role) || !s.isLinked(session.NodeID) {
			continue
		}
		told := nodelink.AgentCrewRole{
			SessionID: session.ID.String(), Run: role.run, Role: role.role, Phones: role.phones, Devices: role.devices, Notifications: role.notifications,
			Suggests: role.suggests,
		}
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
