package agents

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const crewLimitAction = "agent.crew.limit"

const (
	errCrewFull     = crewRefusalError("40 workers of this project are at work, the most that a project may have at the same time. Wait for one of them, or stop one.")
	errCrewStarts   = crewRefusalError("This project started 30 workers within an hour, and may not start more now. End your turn and tell the owner. A message of the owner to you lifts this.")
	errCrewMessages = crewRefusalError("The agents of this project sent each other 60 messages within an hour, and may not send more now. End your turn and say what is open. A message of the owner to the manager lifts this.")
)

type crewBoard struct {
	places crewPlaces

	mutex sync.Mutex
	bells map[uuid.UUID]chan struct{}
	roles map[uuid.UUID]toldRole
	full  map[uuid.UUID]time.Time
}

type toldRole struct {
	run     int64
	role    string
	phones  bool
	devices bool

	notifications bool
	suggests      bool
}

func newCrewBoard() *crewBoard {
	return &crewBoard{places: crewPlaces{taken: map[string]int{}, patience: choosingPatience, settling: turnSettles}, bells: map[uuid.UUID]chan struct{}{}, roles: map[uuid.UUID]toldRole{}, full: map[uuid.UUID]time.Time{}}
}

func (b *crewBoard) bell(projectID uuid.UUID) <-chan struct{} {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if b.bells[projectID] == nil {
		b.bells[projectID] = make(chan struct{})
	}
	return b.bells[projectID]
}

func (b *crewBoard) ring(projectID uuid.UUID) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if bell := b.bells[projectID]; bell != nil {
		close(bell)
		delete(b.bells, projectID)
	}
}

func (b *crewBoard) knows(sessionID uuid.UUID, told toldRole) bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.roles[sessionID] == told
}

func (b *crewBoard) told(sessionID uuid.UUID, told toldRole) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.roles[sessionID] = told
}

func (b *crewBoard) keepRoles(keeps func(sessionID uuid.UUID) bool) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for sessionID := range b.roles {
		if !keeps(sessionID) {
			delete(b.roles, sessionID)
		}
	}
}

func (b *crewBoard) isFirstTime(projectID uuid.UUID, now time.Time) bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if last, isKnown := b.full[projectID]; isKnown && now.Sub(last) < crewWindow {
		return false
	}
	b.full[projectID] = now
	return true
}

func (s *Service) crewCount(ctx context.Context, projectID, managerID uuid.UUID) (store.CountAgentCrewRow, error) {
	count, err := s.queries.CountAgentCrew(ctx, store.CountAgentCrewParams{ProjectID: projectID, ManagerID: managerID, Earliest: s.now().Add(-crewWindow)})
	if err != nil {
		return count, fmt.Errorf("count what the agents of a project did: %w", err)
	}
	return count, nil
}

func (s *Service) crewMayContinue(ctx context.Context, project store.AgentProject, managerID uuid.UUID, startsTurn bool) error {
	count, err := s.crewCount(ctx, project.ID, managerID)
	switch {
	case err != nil:
		return err
	case count.Messages >= mostCrewMessages:
		s.tellCrewLimit(ctx, project, managerID)
		return errCrewMessages
	case startsTurn && count.AtWork >= mostWorkersAtWork:
		return errCrewFull
	default:
		return nil
	}
}

func (s *Service) tellCrewLimit(ctx context.Context, project store.AgentProject, managerID uuid.UUID) {
	if !s.crew.isFirstTime(project.ID, s.now()) {
		return
	}
	s.record(ctx, crewLimitAction, project.ID.String(), core.Refused)
	manager, err := s.find(ctx, managerID)
	if err != nil {
		s.logger.Error("tell the owner that agents reached a limit", "project", project.ID, "error", err)
		return
	}
	s.sendPush(ctx, manager, func(wording.Text) core.Message {
		return core.Message{
			Body:       wording.Say("The agents of %s wrote each other 60 messages within an hour, so they stop now. Write to the manager to let them continue", projectName(project)),
			Key:        sessionKey(manager),
			Data:       map[string]string{"sessionId": manager.ID.String()},
			OnlyPushed: true,
		}
	})
}
