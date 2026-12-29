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
	"github.com/xicko/tsynapse/server/internal/shorten"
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

		ProjectID  *string `json:"projectId,omitempty" pattern:"^([0-9a-fA-F-]{36})?$" doc:"Move the session to this project, whatever folder it works in. Empty gives it back to the project of its folder"`
		NewProject string  `json:"newProject,omitempty" maxLength:"200" doc:"Make a project with this name and move the session there as its manager. Not together with projectId or role. The project goes when its last session leaves it"`
		Role       *string `json:"role,omitempty" enum:"manager,worker,none" doc:"What the session is in its project. A new manager takes the place of the one before, which stays as another conversation. To replace a manager choose the next one, not none"`
	}
}

type wishes struct {
	title    *string
	pinned   *bool
	archived *bool
	handOver *string
	project  *string
	role     *string

	newProject string
	mayLead    bool
}

func (s *Service) changeSession(ctx context.Context, input *ChangeSessionInput) (*core.Output[AgentSession], error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	wanted := wishes{title: input.Body.Title, pinned: cmp.Or(input.Body.Pinned, input.Body.Kept), archived: input.Body.Archived, handOver: input.Body.HandOver, project: input.Body.ProjectID, role: input.Body.Role}
	if input.Body.NewProject != "" {
		if err := s.wishForProject(&wanted, input.Body.NewProject); err != nil {
			return nil, err
		}
	}
	if wants(wanted.pinned) && wants(wanted.archived) {
		return nil, huma.Error422UnprocessableEntity("a session is pinned or archived, not both")
	}
	if wanted.leads() && wants(wanted.archived) {
		return nil, huma.Error422UnprocessableEntity("a manager is not archived")
	}
	if wanted.leads() {
		if err := s.needPhoneToTakeOver(ctx, sessionID); err != nil {
			return nil, problem(err)
		}
	}
	if wanted.project != nil || wanted.role != nil {
		if wanted.mayLead, err = s.mayChooseManagers(ctx); err != nil {
			return nil, problem(err)
		}
	}
	session, err := s.organize(ctx, sessionID, wanted)
	if wanted.project != nil || wanted.role != nil {
		s.recordOutcome(ctx, placeAction, sessionID, err)
	}
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWith(ctx, session)
}

func (s *Service) organize(ctx context.Context, sessionID uuid.UUID, wanted wishes) (store.AgentSession, error) {
	var before, after store.AgentSession
	err := s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		session, err := lockSession(ctx, made.queries, sessionID)
		if err != nil {
			return err
		}
		if wants(wanted.archived) {
			if err := mayArchive(ctx, made.queries, session); err != nil {
				return err
			}
		}
		before = session
		if _, err := made.queries.OrganizeAgentSession(ctx, wanted.in(session)); err != nil {
			return fmt.Errorf("organize an agent session: %w", err)
		}
		after, err = made.move(ctx, session, wanted)
		return err
	})
	if err != nil {
		return store.AgentSession{}, err
	}
	if after.Title != before.Title || after.Pinned != before.Pinned || after.Archived != before.Archived || after.HandsOver != before.HandsOver ||
		after.IsWorker != before.IsWorker || !samePlace(after, before) {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
		s.expectDeliveries()
	}
	if after.Title != before.Title || after.Archived != before.Archived {
		s.events.Publish(events.AgentArtifactsUpdated, events.AgentArtifactsData{SessionID: sessionID.String()})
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

func (w wishes) in(session store.AgentSession) store.OrganizeAgentSessionParams {
	placed := store.OrganizeAgentSessionParams{ID: session.ID, Title: session.Title, Pinned: session.Pinned, Archived: session.Archived, HandsOver: session.HandsOver, TitleBy: session.TitleBy}
	if w.title != nil {
		placed.Title = cmp.Or(shorten.Line(*w.title, titleLimit), usualTitle(session))
		placed.TitleBy = writerOfTitle(*w.title, titleByPerson)
	}
	if w.pinned != nil {
		placed.Pinned = *w.pinned
		placed.Archived = placed.Archived && !*w.pinned
	}
	if w.handOver != nil {
		placed.HandsOver = strings.TrimPrefix(*w.handOver, asInTheRules)
	}
	if w.leads() {
		placed.Archived = false
	}
	if w.archived != nil {
		placed.Archived = *w.archived
		placed.Pinned = placed.Pinned && !*w.archived
	}
	return placed
}

func wants(choice *bool) bool {
	return choice != nil && *choice
}
