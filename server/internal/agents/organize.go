package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

var (
	errWorksOn    = errors.New("the agent still works, stop it before you archive the session")
	errStillWaits = errors.New("messages still wait in this session, send or remove them before you archive it")
)

type ChangeSessionInput struct {
	PathInput
	Body struct {
		Title    *string `json:"title,omitempty" maxLength:"200" doc:"The name of the owner. An empty one brings back the name made of the agent and the folder"`
		Pinned   *bool   `json:"pinned,omitempty" doc:"Pin the session, which takes it out of the archive"`
		Archived *bool   `json:"archived,omitempty" doc:"Archive the session, which takes its pin away. Refused while the agent works or messages wait in the session, and over as soon as somebody sends it a message"`
		Kept     *bool   `json:"kept,omitempty" doc:"The same as pinned, for apps that know only this word"`
		HandOver *string `json:"handOver,omitempty" enum:"default,on,off" doc:"Whether another agent goes on with the task at a usage limit. With default the setting for the agent counts"`
	}
}

type arrangement struct {
	title    *string
	pinned   *bool
	archived *bool
	handOver *string
}

func (s *Service) changeSession(ctx context.Context, input *ChangeSessionInput) (*core.Output[AgentSession], error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	wanted := arrangement{title: input.Body.Title, pinned: cmp.Or(input.Body.Pinned, input.Body.Kept), archived: input.Body.Archived, handOver: input.Body.HandOver}
	if says(wanted.pinned, true) && says(wanted.archived, true) {
		return nil, huma.Error422UnprocessableEntity("a session is pinned or archived, not both")
	}
	session, err := s.organize(ctx, sessionID, wanted)
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWith(ctx, session)
}

func (s *Service) organize(ctx context.Context, sessionID uuid.UUID, wanted arrangement) (store.AgentSession, error) {
	var before, after store.AgentSession
	err := s.locked(ctx, sessionID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
		if says(wanted.archived, true) {
			if err := mayArchive(ctx, queries, session); err != nil {
				return err
			}
		}
		before = session
		saved, err := queries.OrganizeAgentSession(ctx, wanted.in(session))
		if err != nil {
			return fmt.Errorf("organize an agent session: %w", err)
		}
		after = saved
		return nil
	})
	if err != nil {
		return store.AgentSession{}, err
	}
	if after.Title != before.Title || after.Pinned != before.Pinned || after.Archived != before.Archived || after.HandsOver != before.HandsOver {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
		s.expectDeliveries()
	}
	return after, nil
}

func mayArchive(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
	if !isTurnOver(session) {
		return errWorksOn
	}
	waiting, err := queries.ListWaitingAgentMessages(ctx, session.ID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if len(waiting) > 0 {
		return errStillWaits
	}
	return nil
}

func (a arrangement) in(session store.AgentSession) store.OrganizeAgentSessionParams {
	placed := store.OrganizeAgentSessionParams{ID: session.ID, Title: session.Title, Pinned: session.Pinned, Archived: session.Archived, HandsOver: session.HandsOver}
	if a.title != nil {
		placed.Title = titleFor(*a.title, session.Provider, session.Directory)
	}
	if a.pinned != nil {
		placed.Pinned = *a.pinned
		placed.Archived = placed.Archived && !*a.pinned
	}
	if a.handOver != nil {
		placed.HandsOver = strings.TrimPrefix(*a.handOver, asInTheRules)
	}
	if a.archived != nil {
		placed.Archived = *a.archived
		placed.Pinned = placed.Pinned && !*a.archived
	}
	return placed
}

func says(choice *bool, value bool) bool {
	return choice != nil && *choice == value
}
