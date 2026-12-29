package agents

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const listedPrompt = 300

type describedSessions struct {
	known  described
	goesOn map[uuid.UUID]bool
	chains chains
	roles  roles
	forks  forks
	tokens map[uuid.UUID]AgentTokens
	left   map[uuid.UUID]AgentArtifactCount

	allowances map[uuid.UUID]AgentAllowanceUse
}

func (s *Service) describeSessions(ctx context.Context, rows ...store.AgentSession) (describedSessions, error) {
	known, err := s.describe(ctx, attachmentsOfSessions(rows))
	if err != nil {
		return describedSessions{}, err
	}
	goesOn, err := s.betweenTurns(ctx, rows)
	if err != nil {
		return describedSessions{}, err
	}
	linked, err := s.chainsOf(ctx, rows...)
	if err != nil {
		return describedSessions{}, err
	}
	leading, err := s.rolesOf(ctx, rows...)
	if err != nil {
		return describedSessions{}, err
	}
	branched, err := s.forksOf(ctx, rows...)
	if err != nil {
		return describedSessions{}, err
	}
	used, err := s.tokensOf(ctx, rows)
	if err != nil {
		return describedSessions{}, err
	}
	allowed, err := s.allowancesOf(ctx, sessionIDsOf(rows)...)
	if err != nil {
		return describedSessions{}, err
	}
	left, err := s.artifactsOf(ctx, rows)
	return describedSessions{known: known, goesOn: goesOn, chains: linked, roles: leading, forks: branched, tokens: used, allowances: allowed, left: left}, err
}

func (s *Service) betweenTurns(ctx context.Context, rows []store.AgentSession) (map[uuid.UUID]bool, error) {
	var resting []uuid.UUID
	for _, row := range rows {
		if row.State == stateIdle && s.isLinked(row.NodeID) {
			resting = append(resting, row.ID)
		}
	}
	if len(resting) == 0 {
		return map[uuid.UUID]bool{}, nil
	}
	messages, err := s.queries.ListQueuedAgentMessages(ctx, resting)
	if err != nil {
		return nil, fmt.Errorf("list the queues of agent sessions: %w", err)
	}
	waiting := map[uuid.UUID][]store.AgentMessage{}
	for _, message := range messages {
		waiting[message.SessionID] = append(waiting[message.SessionID], message)
	}
	goesOn := map[uuid.UUID]bool{}
	for _, row := range rows {
		goesOn[row.ID] = s.goesOn(row, waiting[row.ID])
	}
	return goesOn, nil
}

func (d describedSessions) listed(row store.AgentSession) AgentSession {
	session := d.session(row)
	session.Prompt = shorten.To(session.Prompt, listedPrompt)
	session.SuggestedMessage = ""
	return session
}

func (d describedSessions) session(row store.AgentSession) AgentSession {
	session := toSession(row)
	session.Attachments = d.known.of(row.Attachments)
	session.HandOver = d.chains.describe(row)
	session.ProjectID, session.Role = d.roles.of(row)
	session.ForkedFrom, session.Forks = d.forks.link(row.ForkedFrom, row.ForkedAt), d.forks.made[row.ID]
	session.OpinionOf, session.Opinions = d.forks.link(row.OpinionOf, row.OpinionAt), d.forks.opinions[row.ID]
	session.ConversationFrom = row.ConversationFrom
	session.Moved = row.ProjectChosen && session.ProjectID != ""
	if used, isCounted := d.tokens[row.ID]; isCounted {
		session.Tokens = &used
	}
	if allowance, isSet := d.allowances[row.ID]; isSet {
		session.Allowance = &allowance
	}
	if left, isAny := d.left[row.ID]; isAny {
		session.Artifacts = &left
	}
	if d.goesOn[row.ID] {
		session.State = stateWorking
	}
	return session
}
