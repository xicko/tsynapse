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
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	defaultPolicy = "ask"
	orderUpdated  = "updated"
)

func (s *Service) listSessions(ctx context.Context, input *ListInput) (*core.Output[core.Page[AgentSession]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	query := store.ListAgentSessionsParams{Before: before, State: input.State, RowLimit: int64(input.Limit) + 1}
	if input.GroupID != "" {
		groupID, err := uuid.Parse(input.GroupID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("the group id is not valid")
		}
		query.GroupID = &groupID
	}
	list := s.queries.ListAgentSessions
	if input.Order == orderUpdated {
		list = s.recentSessions
	}
	rows, err := list(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list agent sessions: %w", err)
	}
	page := core.NewPage(rows, input.Limit, toSession, func(row store.AgentSession) uuid.UUID { return row.ID })
	return &core.Output[core.Page[AgentSession]]{Body: page}, nil
}

func (s *Service) recentSessions(ctx context.Context, query store.ListAgentSessionsParams) ([]store.AgentSession, error) {
	return s.queries.ListRecentAgentSessions(ctx, store.ListRecentAgentSessionsParams(query))
}

func (s *Service) startSessions(ctx context.Context, input *StartAgentsInput) (*core.Output[AgentSessionList], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	prompt := storable(input.Body.Prompt)
	if strings.TrimSpace(prompt) == "" {
		return nil, blank("body.prompt")
	}
	sessions, err := s.start(ctx, order{
		caller:  caller,
		prompt:  prompt,
		title:   input.Body.Title,
		policy:  cmp.Or(input.Body.ApprovalPolicy, defaultPolicy),
		targets: input.Body.Targets,
		key:     input.IdempotencyKey,
	})
	if err != nil {
		return nil, problem(err)
	}
	list := AgentSessionList{Items: make([]AgentSession, 0, len(sessions))}
	for _, session := range sessions {
		list.Items = append(list.Items, toSession(session))
	}
	return &core.Output[AgentSessionList]{Body: list}, nil
}

func (s *Service) getSession(ctx context.Context, input *PathInput) (*core.Output[AgentSession], error) {
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[AgentSession]{Body: toSession(session)}, nil
}

func (s *Service) changeSession(ctx context.Context, input *ChangeSessionInput) (*core.Output[AgentSession], error) {
	if input.Body.Kept == nil {
		return s.getSession(ctx, &input.PathInput)
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	session, err := s.keep(ctx, sessionID, *input.Body.Kept)
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[AgentSession]{Body: toSession(session)}, nil
}

func (s *Service) deleteSession(ctx context.Context, input *PathInput) (*core.Empty, error) {
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	err = s.remove(ctx, sessionID)
	s.recordOutcome(ctx, deleteAction, sessionID, err)
	return nil, problem(err)
}

func (s *Service) stopSession(ctx context.Context, input *PathInput) (*core.Empty, error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	err = s.stop(ctx, caller, sessionID)
	s.recordOutcome(ctx, stopAction, sessionID, err)
	return nil, problem(err)
}

func (s *Service) sendMessage(ctx context.Context, input *AgentMessageInput) (*core.Output[SentMessage], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	text := storable(input.Body.Text)
	if strings.TrimSpace(text) == "" {
		return nil, blank("body.text")
	}
	queued := false
	if input.IdempotencyKey == "" {
		err = s.send(ctx, sessionID, text)
	} else {
		queued, err = s.say(ctx, caller, sessionID, text, input.IdempotencyKey)
	}
	s.recordOutcome(ctx, messageAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return &core.Output[SentMessage]{Body: SentMessage{Queued: queued}}, nil
}

func (s *Service) listMessages(ctx context.Context, input *PathInput) (*core.Output[WaitingMessageList], error) {
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	if _, err := s.find(ctx, sessionID); err != nil {
		return nil, problem(err)
	}
	rows, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list waiting agent messages: %w", err)
	}
	list := WaitingMessageList{Items: make([]WaitingMessage, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, toWaitingMessage(row))
	}
	return &core.Output[WaitingMessageList]{Body: list}, nil
}

func (s *Service) removeMessage(ctx context.Context, input *WaitingMessageInput) (*core.Empty, error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	messageID, err := uuid.Parse(input.MessageID)
	if err != nil {
		return nil, problem(errUnknownMessage)
	}
	return nil, problem(s.takeBack(ctx, sessionID, messageID))
}

func (s *Service) listEvents(ctx context.Context, input *EventsInput) (*core.Output[AgentEventList], error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	if _, err := s.find(ctx, sessionID); err != nil {
		return nil, problem(err)
	}
	rows, err := s.queries.ListAgentEvents(ctx, store.ListAgentEventsParams{SessionID: sessionID, After: input.After, RowLimit: int64(input.Limit)})
	if err != nil {
		return nil, fmt.Errorf("list agent events: %w", err)
	}
	list := AgentEventList{Items: make([]AgentEvent, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, toEvent(row))
	}
	return &core.Output[AgentEventList]{Body: list}, nil
}

func (s *Service) listApprovals(ctx context.Context, input *ApprovalsInput) (*core.Output[core.Page[AgentApproval]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListAgentApprovals(ctx, store.ListAgentApprovalsParams{Before: before, Status: input.Status, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list agent approvals: %w", err)
	}
	page := core.NewPage(rows, input.Limit, toApproval, func(row store.AgentApproval) uuid.UUID { return row.ID })
	return &core.Output[core.Page[AgentApproval]]{Body: page}, nil
}

func (s *Service) getApproval(ctx context.Context, input *ApprovalPathInput) (*core.Output[AgentApproval], error) {
	approvalID, err := approvalIDFrom(input)
	if err != nil {
		return nil, err
	}
	approval, err := s.findApproval(ctx, approvalID)
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[AgentApproval]{Body: toApproval(approval)}, nil
}

func (s *Service) decideApproval(ctx context.Context, input *DecideApprovalInput) (*core.Output[AgentApproval], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	approvalID, err := approvalIDFrom(&input.ApprovalPathInput)
	if err != nil {
		return nil, err
	}
	approval, err := s.decide(ctx, caller, approvalID, answer{
		allow:      input.Body.Decision == "allow",
		forSession: input.Body.ForSession,
		reason:     strings.TrimSpace(storable(input.Body.Reason)),
	})
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[AgentApproval]{Body: toApproval(approval)}, nil
}

func (s *Service) recordOutcome(ctx context.Context, action string, sessionID uuid.UUID, err error) {
	switch {
	case err == nil:
		s.record(ctx, action, sessionID.String(), core.Succeeded)
	case !errors.Is(err, errUnknownSession):
		s.record(ctx, action, sessionID.String(), core.Failed)
	}
}

func callerOf(ctx context.Context) (identity.Caller, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return identity.Caller{}, huma.Error401Unauthorized("the caller is unknown")
	}
	return caller, nil
}

func sessionIDFrom(input *PathInput) (uuid.UUID, error) {
	id, err := uuid.Parse(input.SessionID)
	if err != nil {
		return uuid.UUID{}, problem(errUnknownSession)
	}
	return id, nil
}

func approvalIDFrom(input *ApprovalPathInput) (uuid.UUID, error) {
	id, err := uuid.Parse(input.ApprovalID)
	if err != nil {
		return uuid.UUID{}, problem(errUnknownApproval)
	}
	return id, nil
}

func blank(location string) error {
	return huma.Error422UnprocessableEntity("the text is blank", &huma.ErrorDetail{Location: location, Message: "expected text that is not blank"})
}

func problem(err error) error {
	switch {
	case errors.Is(err, errUnknownSession), errors.Is(err, errUnknownApproval), errors.Is(err, errUnknownMessage):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, errDecided), errors.Is(err, errTooLate), errors.Is(err, errCannotContinue), errors.Is(err, errChanged),
		errors.Is(err, errReused), errors.Is(err, errDropped), errors.Is(err, errFull), errors.Is(err, errStillRuns), errors.Is(err, errNoTurn):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, errNotRepeatable):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, errNotAsking), errors.Is(err, errStopping):
		return huma.Error503ServiceUnavailable(err.Error())
	default:
		return err
	}
}

func toSession(row store.AgentSession) AgentSession {
	session := AgentSession{
		ID:             row.ID.String(),
		NodeID:         row.NodeID,
		Provider:       row.Provider,
		Directory:      row.Directory,
		Title:          row.Title,
		Prompt:         row.Prompt,
		Model:          row.Model,
		ApprovalPolicy: row.ApprovalPolicy,
		State:          row.State,
		Failure:        row.Failure,
		Unanswered:     row.Unanswered,
		LastTool:       row.LastTool,
		QuietSince:     row.QuietSince,
		Continues:      row.Continues,
		Background:     row.Background,
		Kept:           row.Kept,
		RemovedThrough: row.RemovedThrough,
		LastSequence:   row.LastSequence,
		CreatedBy:      row.CreatedBy,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		EndedAt:        row.EndedAt,
	}
	if row.Continues == continuesLimit {
		session.ContinuesAt = row.ContinueAt
	}
	if row.GroupID != nil {
		session.GroupID = row.GroupID.String()
	}
	return session
}

func toEvent(row store.AgentEvent) AgentEvent {
	return AgentEvent{Sequence: row.Sequence, Kind: row.Kind, Text: row.Body, Tool: row.Tool, Detail: row.Detail, At: row.At}
}

func toApproval(row store.AgentApproval) AgentApproval {
	return AgentApproval{
		ID:         row.ID.String(),
		SessionID:  row.SessionID.String(),
		Tool:       row.Tool,
		Summary:    row.Summary,
		Status:     row.Status,
		Reason:     row.Reason,
		DecidedBy:  row.DecidedBy,
		Repeatable: row.Repeatable,
		ForSession: row.ForSession,
		CreatedAt:  row.CreatedAt,
		ExpiresAt:  row.ExpiresAt,
		DecidedAt:  row.DecidedAt,
	}
}
