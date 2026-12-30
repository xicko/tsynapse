package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	orderUpdated = "updated"
)

func (s *Service) listSessions(ctx context.Context, input *ListInput) (*core.Output[core.Page[AgentSession]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	query := store.ListAgentSessionsParams{Before: before, State: input.State, Archived: input.Archived, OnlyQuestions: input.Question, RowLimit: int64(input.Limit) + 1}
	if input.GroupID != "" {
		groupID, err := uuid.Parse(input.GroupID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("the group id is not valid")
		}
		query.GroupID = &groupID
	}
	if input.ProjectID != "" {
		projectID, err := projectIDFrom(input.ProjectID)
		if err != nil {
			return nil, err
		}
		query.ProjectID = &projectID
	}
	list := s.queries.ListAgentSessions
	if input.Order == orderUpdated {
		list = s.recentSessions
	}
	rows, err := list(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list agent sessions: %w", err)
	}
	known, err := s.describeSessions(ctx, rows...)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(rows, input.Limit, known.listed, func(row store.AgentSession) uuid.UUID { return row.ID })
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
	attachments, err := core.ParseIDs("body.attachments", input.Body.Attachments)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(prompt) == "" && len(attachments) == 0 {
		return nil, blank("body.prompt")
	}
	if err := checkTargets(input.Body.Targets, input.Body.AsManager); err != nil {
		return nil, err
	}
	wanted := order{
		caller:  caller,
		prompt:  prompt,
		title:   input.Body.Title,
		policy:  input.Body.ApprovalPolicy,
		targets: input.Body.Targets,
		key:     input.IdempotencyKey,

		attachments: attachments,
		planFirst:   input.Body.PlanFirst,
		asManager:   input.Body.AsManager,
	}
	if input.Body.Allowance != nil {
		if input.Body.Allowance.isEmpty() {
			return nil, errEmptyAllowance
		}
		wanted.allowance = *input.Body.Allowance
	}
	sessions, err := s.startOnce(ctx, wanted)
	s.noteStart(ctx, sessions...)
	if err != nil {
		return nil, problem(err)
	}
	known, err := s.describeSessions(ctx, sessions...)
	if err != nil {
		return nil, err
	}
	list := AgentSessionList{Items: make([]AgentSession, 0, len(sessions))}
	for _, session := range sessions {
		list.Items = append(list.Items, known.session(session))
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
	return s.answerWith(ctx, session)
}

func (s *Service) answerWith(ctx context.Context, session store.AgentSession) (*core.Output[AgentSession], error) {
	known, err := s.describeSessions(ctx, session)
	if err != nil {
		return nil, err
	}
	shown := known.session(session)
	shown.Tasks, shown.Goal = tasksOf(session, true), goalOf(session)
	return &core.Output[AgentSession]{Body: shown}, nil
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
	asked := request{text: storable(input.Body.Text), afterTurn: input.Body.When == whenAfterTurn}
	if asked.attachments, err = core.ParseIDs("body.attachments", input.Body.Attachments); err != nil {
		return nil, err
	}
	if strings.TrimSpace(asked.text) == "" && len(asked.attachments) == 0 {
		return nil, blank("body.text")
	}
	if asked.afterTurn && input.IdempotencyKey == "" {
		return nil, huma.Error422UnprocessableEntity("a message for after the turn needs an Idempotency-Key")
	}
	queued := false
	if input.IdempotencyKey == "" {
		err = s.send(ctx, caller, sessionID, asked)
	} else {
		queued, err = s.say(ctx, caller, sessionID, asked, input.IdempotencyKey)
	}
	s.recordOutcome(ctx, messageAction, sessionID, err)
	s.noteUse(ctx, sessionID, err)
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
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	rows, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list waiting agent messages: %w", err)
	}
	known, err := s.describe(ctx, attachmentsOfMessages(rows))
	if err != nil {
		return nil, err
	}
	list := WaitingMessageList{Items: make([]WaitingMessage, 0, len(rows)), Held: s.queueHeld(session, rows)}
	for _, row := range rows {
		list.Items = append(list.Items, known.message(row))
	}
	return &core.Output[WaitingMessageList]{Body: list}, nil
}

func (s *Service) removeMessage(ctx context.Context, input *WaitingMessageInput) (*core.Empty, error) {
	sessionID, messageID, err := input.ids()
	if err != nil {
		return nil, err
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
	known, err := s.describe(ctx, attachmentsOfEvents(rows))
	if err != nil {
		return nil, err
	}
	list := AgentEventList{Items: make([]AgentEvent, 0, len(rows))}
	for _, row := range rows {
		event, err := known.event(row)
		if err != nil {
			return nil, err
		}
		list.Items = append(list.Items, event)
	}
	list.Items = input.apply(list.Items)
	return &core.Output[AgentEventList]{Body: list}, nil
}

func (s *Service) listApprovals(ctx context.Context, input *ApprovalsInput) (*core.Output[core.Page[AgentApproval]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	query := store.ListAgentApprovalsParams{Before: before, Status: input.Status, RowLimit: int64(input.Limit) + 1}
	if input.ProjectID != "" {
		projectID, err := projectIDFrom(input.ProjectID)
		if err != nil {
			return nil, err
		}
		query.ProjectID = &projectID
	}
	rows, err := s.queries.ListAgentApprovals(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list agent approvals: %w", err)
	}
	known, err := s.askersOf(ctx, rows...)
	if err != nil {
		return nil, err
	}
	var failure error
	page := core.NewPage(rows, input.Limit, func(row store.AgentApproval) AgentApproval {
		approval, err := known.approval(row)
		failure = errors.Join(failure, err)
		return approval
	}, func(row store.AgentApproval) uuid.UUID { return row.ID })
	return &core.Output[core.Page[AgentApproval]]{Body: page}, failure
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
	return s.answerWithApproval(ctx, approval)
}

func (s *Service) decideApproval(ctx context.Context, input *DecideApprovalInput) (*core.Output[AgentApproval], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	if input.Body.Decision == decisionAllow && !caller.IsPerson() {
		return nil, huma.Error403Forbidden("only a person can approve this, and this device has no owner")
	}
	approvalID, err := approvalIDFrom(&input.ApprovalPathInput)
	if err != nil {
		return nil, err
	}
	answers, err := answersFrom(input.Body.Answers)
	if err != nil {
		return nil, err
	}
	approval, err := s.decide(ctx, caller, approvalID, answer{
		allow:      input.Body.Decision == decisionAllow,
		keep:       input.Body.Keep,
		forSession: input.Body.ForSession,
		reason:     strings.TrimSpace(storable(input.Body.Reason)),
		signature:  input.Body.Signature,
		answers:    answers,
		always:     alwaysOn(input.Body.Always),
	})
	if refusal := notGiverError(""); errors.As(err, &refusal) {
		return nil, huma.Error403Forbidden(refusal.Error())
	}
	if refusal := notApproverError(""); errors.As(err, &refusal) {
		return nil, needsPhone(refusal)
	}
	if err != nil {
		return nil, problem(whyNotSigned(err))
	}
	return s.answerWithApproval(ctx, approval)
}

func (s *Service) removeDecision(ctx context.Context, input *ApprovalPathInput) (*core.Output[AgentApproval], error) {
	approvalID, err := approvalIDFrom(input)
	if err != nil {
		return nil, err
	}
	approval, err := s.takeBackAnswer(ctx, approvalID)
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWithApproval(ctx, approval)
}

func (s *Service) recordOutcome(ctx context.Context, action string, sessionID uuid.UUID, err error) {
	switch {
	case err == nil:
		s.record(ctx, action, sessionID.String(), core.Succeeded)
	case !errors.Is(err, errUnknownSession):
		s.record(ctx, action, sessionID.String(), core.Failed)
	}
}

func alwaysOn(always *AlwaysAllow) []string {
	if always == nil {
		return nil
	}
	return always.NodeIDs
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
	case errors.Is(err, errNoQueue), errors.Is(err, errNoForks), errors.Is(err, errNoQuestions):
		return core.Problem(http.StatusConflict, olderNode, err.Error()+".")
	case errors.Is(err, errUnknownSession), errors.Is(err, errUnknownApproval), errors.Is(err, errUnknownMessage), errors.Is(err, errUnknownHelper),
		errors.Is(err, errUnknownProject), errors.Is(err, errNoAnswer), errors.Is(err, errUnknownPage), errors.Is(err, errNotNamed), errors.Is(err, errUnknownTodo), errors.Is(err, errUnknownArtifact), errors.Is(err, errUnknownRule), errors.Is(err, errNoMessageToRewind):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, errDecided), errors.Is(err, errTooLate), errors.Is(err, errNoKeptAnswer), errors.Is(err, errCannotContinue), errors.Is(err, errChanged), errors.Is(err, errNotOverloaded),
		errors.Is(err, errReused), errors.Is(err, errDropped), errors.Is(err, errFull), errors.Is(err, errStillRuns), errors.Is(err, errWorksOn), errors.Is(err, errStillWaits), errors.Is(err, errNoTurn), errors.Is(err, errOtherTurn), errors.Is(err, errOlderNode), errors.Is(err, errCannotPlan),
		errors.Is(err, errNoWorktrees), errors.Is(err, errWorktreeRemoved), errors.Is(err, errWorktreeInUse), errors.Is(err, errNoWorktree), errors.Is(err, errWorktreeShared), errors.Is(err, errWorktreeJudged),
		errors.Is(err, errWorkerProject), errors.Is(err, errWorkerComputer), errors.Is(err, errEdited), errors.Is(err, errNotQueued), errors.Is(err, errNeedsManager), errors.Is(err, errNoProjectYet), errors.Is(err, errManyPages), errors.Is(err, errQuestionApart),
		errors.Is(err, errManyRules), errors.Is(err, errStarForFile), errors.Is(err, errTodoSettled), errors.Is(err, errTodoChanged), errors.Is(err, errTodoToldOf),
		errors.Is(err, errOpinionAtWork), errors.Is(err, errNoSuchAgent), errors.Is(err, errJudgesAnOpinion), errors.Is(err, errNothingChanged), errors.As(err, new(cannotJudgeError)), errors.As(err, new(takenFolderError)):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, errAttachmentGone):
		return core.Problem(http.StatusUnprocessableEntity, attachmentGone, err.Error())
	case errors.Is(err, errUnknownAttachment):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, errNeverAlways), errors.Is(err, errOtherPlaces), errors.Is(err, errNotTrusted), errors.Is(err, errNotRepeatable), errors.Is(err, errNeedsAnswers), errors.Is(err, errWrongAnswers), errors.Is(err, errOnlyWords), errors.Is(err, errCutRequest), errors.Is(err, errNothingToPlan),
		errors.Is(err, errOneSession), errors.Is(err, errSameProject), errors.Is(err, errStaysManager), errors.Is(err, errNotInProject), errors.Is(err, errTodoAnswer), errors.Is(err, errTodoLaterWhen), errors.Is(err, errSeveralInFolder), errors.Is(err, errNoFolderThere):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, errNotAsking), errors.Is(err, errStopping), errors.Is(err, errQuestionAway):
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
		Directory:      shownDirectory(row),
		Title:          row.Title,
		Prompt:         row.Prompt,
		Model:          row.Model,
		Effort:         row.Effort,
		ApprovalPolicy: row.ApprovalPolicy,
		BegunPolicy:    row.BegunPolicy,
		RunningModel:   row.RunningModel,
		RunningEffort:  row.RunningEffort,
		Room:           roomOf(row),
		State:          row.State,
		Failure:        row.Failure,
		Unanswered:     row.Unanswered,
		LastTool:       row.LastTool,
		QuietSince:     row.QuietSince,
		Continues:      row.Continues,
		Background:     row.Background,
		Helpers:        row.Helpers,
		Pinned:         row.Pinned,
		Archived:       row.Archived,
		Kept:           row.Pinned,
		SeenThrough:    row.SeenThrough,
		RemovedThrough: row.RemovedThrough,
		LastSequence:   row.LastSequence,
		BegunBy:        row.BegunBy,
		CreatedBy:      row.CreatedBy,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		EndedAt:        row.EndedAt,
		Planning:       row.Plan == planWanted,
		Worktree:       toWorktree(row),
		Tasks:          tasksOf(row, false),
		Loops:          loopsOf(row),
		Question:       row.IsQuestion,

		SuggestedMessage: row.SuggestedMessage,
		SuggestedTitle:   row.SuggestedTitle,
		WithoutChecks:    withoutChecksOf(row),
		Rewound:          rewoundParts(row),
		Overload:         overloadOf(row),
		SwitchedFrom:     row.SwitchedFrom,
	}
	if row.Continues == continuesLimit {
		session.ContinuesAt = row.ContinueAt
	}
	session.actsAs(row)
	if row.GroupID != nil {
		session.GroupID = row.GroupID.String()
	}
	return session
}

func (s *Service) answerWithApproval(ctx context.Context, row store.AgentApproval) (*core.Output[AgentApproval], error) {
	known, err := s.askersOf(ctx, row)
	if err != nil {
		return nil, err
	}
	approval, err := known.approval(row)
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentApproval]{Body: approval}, nil
}

func toApproval(row store.AgentApproval) (AgentApproval, error) {
	approval := AgentApproval{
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
		Kind:       row.Kind,
		Dangers:    row.Dangers,
	}
	var err error
	if approval.Questions, err = read[AgentQuestion](row.Questions); err != nil {
		return AgentApproval{}, err
	}
	if approval.Helper, err = toHelperName(row.Helper); err != nil {
		return AgentApproval{}, err
	}
	if approval.Command, err = toApprovalCommand(row); err != nil {
		return AgentApproval{}, err
	}
	if approval.Worker, err = toWorker(row); err != nil {
		return AgentApproval{}, err
	}
	if row.RuleID != nil {
		approval.RuleID = row.RuleID.String()
	}
	if approval.Answers, err = read[AgentAnswer](row.Answers); err != nil {
		return AgentApproval{}, err
	}
	kept, err := keptIn(row)
	if kept != nil {
		approval.KeptAnswer = &kept.AgentKeptAnswer
	}
	return approval, err
}
