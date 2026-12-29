package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	begunBySchedule = "schedule"
	scheduledPrompt = "scheduled"

	resultWaiting    = "waiting"
	resultWorking    = "working"
	resultFinished   = "finished"
	resultUnanswered = "unanswered"
	resultStopped    = "stopped"
	resultFailed     = "failed"
	resultLimit      = "limit"
	resultDropped    = "dropped"

	awayReason     = "the computer is not connected"
	folderTaken    = "another agent works in this folder"
	stillInTurn    = "the agent still works on its turn"
	needsAnswer    = "the agent waits for an answer"
	needsLook      = "the turn before did not end as it should, so its messages wait"
	sessionGone    = "the session was deleted"
	takenBack      = "it was taken back"
	notReadyReason = "the computer could not take it yet"
	nobodyAnswered = "nobody answered a request of the agent"
	stoppedReason  = "the agent was stopped"
	limitReason    = "the agent stopped at its usage limit"
	failedReason   = "the agent failed"
)

func (s *Service) CheckPrompt(ctx context.Context, wanted core.ScheduledPrompt) (core.CheckedPrompt, error) {
	if wanted.SessionID == "" {
		return s.checkNewSession(ctx, wanted)
	}
	about, err := s.checkSession(ctx, wanted)
	return core.CheckedPrompt{About: about}, err
}

func (s *Service) checkSession(ctx context.Context, wanted core.ScheduledPrompt) (title string, err error) {
	sessionID, err := uuid.Parse(wanted.SessionID)
	if err != nil {
		return "", &core.RefusedPromptError{Field: "sessionId", Reason: "there is no such session"}
	}
	session, err := s.find(ctx, sessionID)
	switch {
	case errors.Is(err, errUnknownSession):
		return "", &core.RefusedPromptError{Field: "sessionId", Reason: "there is no such session"}
	case err != nil:
		return "", err
	case !isActive(session.State) && session.ResumeToken == "":
		return "", &core.RefusedPromptError{Field: "sessionId", Reason: errCannotContinue.Error()}
	case session.WorktreeRemoved:
		return "", &core.RefusedPromptError{Field: "sessionId", Reason: errWorktreeRemoved.Error()}
	}
	return session.Title, nil
}

func (s *Service) checkNewSession(ctx context.Context, wanted core.ScheduledPrompt) (core.CheckedPrompt, error) {
	for _, needed := range []struct{ field, value, reason string }{
		{"nodeId", wanted.NodeID, "expected a computer"},
		{"provider", wanted.Provider, "expected an agent, such as claude or codex"},
		{"directory", wanted.Directory, "expected a folder"},
	} {
		if strings.TrimSpace(needed.value) == "" {
			return core.CheckedPrompt{}, &core.RefusedPromptError{Field: needed.field, Reason: needed.reason}
		}
	}
	policy := s.policiesFor(ctx, order{policy: wanted.ApprovalPolicy, targets: []AgentTarget{{NodeID: wanted.NodeID, Provider: wanted.Provider}}})[0]
	if !slices.Contains(policiesByReach, policy) {
		return core.CheckedPrompt{}, &core.RefusedPromptError{Field: "approvalPolicy", Reason: fmt.Sprintf("expected one of %s", strings.Join(policiesByReach, ", "))}
	}
	if wanted.PlanFirst && policy == readOnlyPolicy {
		return core.CheckedPrompt{}, &core.RefusedPromptError{Field: "planFirst", Reason: errNothingToPlan.Error()}
	}
	return core.CheckedPrompt{About: titleFor("", wanted.Provider, wanted.Directory), ApprovalPolicy: policy}, nil
}

func (s *Service) ComputerOf(ctx context.Context, wanted core.ScheduledPrompt) (string, error) {
	if wanted.SessionID == "" {
		return wanted.NodeID, nil
	}
	session, err := s.findNamed(ctx, wanted.SessionID)
	return session.NodeID, err
}

func (s *Service) PromptsMoved() <-chan struct{} {
	return s.promptsMoved
}

func (s *Service) DeliverPrompt(ctx context.Context, wanted core.ScheduledPrompt) (core.PromptProgress, error) {
	ctx = identity.WithCaller(context.WithoutCancel(ctx), wanted.Maker)
	progress, isKnown, err := s.followScheduled(ctx, wanted.RunID)
	switch {
	case err != nil || isKnown:
		return progress, err
	case wanted.Begun:
		return core.PromptProgress{State: core.PromptFailed, Reason: sessionGone, Gone: wanted.SessionID != ""}, nil
	case !s.mayUse(wanted.Maker):
		return core.PromptProgress{State: core.PromptFailed, Reason: notAllowedReason}, nil
	case wanted.SessionID != "":
		return s.sendScheduled(ctx, wanted)
	default:
		return s.startScheduled(ctx, wanted)
	}
}

func waits(sessionID, reason string) core.PromptProgress {
	return core.PromptProgress{State: core.PromptWaits, SessionID: sessionID, Reason: reason}
}

func waitsUntilLinked(sessionID, nodeID string) core.PromptProgress {
	return core.PromptProgress{State: core.PromptWaits, SessionID: sessionID, Reason: awayReason, Away: true, NodeID: nodeID}
}

func (s *Service) readiness(sessionID, nodeID string) (progress core.PromptProgress, isReady bool) {
	switch {
	case !s.isReady(nodeID):
		return waitsUntilLinked(sessionID, nodeID), false
	case !s.isCareful(nodeID):
		return core.PromptProgress{State: core.PromptFailed, SessionID: sessionID, Reason: core.TooOld(core.ThisComputer, "start a prompt only once")}, false
	default:
		return core.PromptProgress{}, true
	}
}

func (s *Service) startScheduled(ctx context.Context, wanted core.ScheduledPrompt) (core.PromptProgress, error) {
	if progress, isReady := s.readiness("", wanted.NodeID); !isReady {
		return progress, nil
	}
	created, err := s.createScheduled(ctx, wanted)
	switch {
	case errors.Is(err, errFolderTaken):
		return waits("", folderTaken), nil
	case errors.Is(err, errRepeated):
		return core.PromptProgress{State: core.PromptFailed, Reason: sessionGone}, nil
	case err != nil:
		return core.PromptProgress{}, err
	}
	if err := s.openLate(ctx, created.ID); err != nil {
		return core.PromptProgress{}, err
	}
	progress, _, err := s.followScheduled(ctx, wanted.RunID)
	return progress, err
}

func (s *Service) createScheduled(ctx context.Context, wanted core.ScheduledPrompt) (store.AgentSession, error) {
	policy := policiesByReach[reachOf(wanted.ApprovalPolicy)]
	if wanted.WorktreeFrom == "" && policy != readOnlyPolicy {
		release, err := s.holdFolder(ctx, wanted.NodeID, wanted.Directory)
		if err != nil {
			return store.AgentSession{}, err
		}
		defer release()
	}
	created, err := s.create(ctx, order{
		caller:  wanted.Maker,
		prompt:  storable(wanted.Text),
		title:   wanted.Title,
		policy:  policy,
		key:     wanted.RunID.String(),
		begunBy: cmp.Or(wanted.BegunBy, begunBySchedule),

		planFirst:   wanted.PlanFirst,
		attachments: []uuid.UUID{},
		runID:       &wanted.RunID,

		targets: []AgentTarget{{
			NodeID: wanted.NodeID, Provider: wanted.Provider, Directory: wanted.Directory,
			Model: wanted.Model, Effort: wanted.Effort, WorktreeFrom: wanted.WorktreeFrom,
		}},
	}, []string{policy})
	if err != nil {
		return store.AgentSession{}, err
	}
	return created[0], nil
}

func (s *Service) sendScheduled(ctx context.Context, wanted core.ScheduledPrompt) (core.PromptProgress, error) {
	session, err := s.findNamed(ctx, wanted.SessionID)
	if errors.Is(err, errUnknownSession) {
		return core.PromptProgress{State: core.PromptFailed, Reason: sessionGone, Gone: true}, nil
	}
	if err != nil {
		return core.PromptProgress{}, err
	}
	if progress, isReady := s.readiness(wanted.SessionID, session.NodeID); !isReady {
		return progress, nil
	}
	err = s.sayScheduled(ctx, wanted, session)
	s.recordScheduled(ctx, session.ID, err)
	if err != nil {
		return refusedOrLater(session, err)
	}
	progress, _, err := s.followScheduled(ctx, wanted.RunID)
	return progress, err
}

func (s *Service) findNamed(ctx context.Context, name string) (store.AgentSession, error) {
	sessionID, err := uuid.Parse(name)
	if err != nil {
		return store.AgentSession{}, errUnknownSession
	}
	return s.find(ctx, sessionID)
}

func (s *Service) sayScheduled(ctx context.Context, wanted core.ScheduledPrompt, session store.AgentSession) error {
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, session.ID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	isBusy := !isTurnOver(session) || s.goesOn(session, waiting)
	if !isBusy && session.ApprovalPolicy != readOnlyPolicy {
		release, err := s.holdFolderOf(ctx, session)
		if err != nil {
			return err
		}
		defer release()
	}
	_, err = s.say(ctx, wanted.Maker, session.ID, request{text: storable(wanted.Text), afterTurn: isBusy, runID: &wanted.RunID}, wanted.RunID.String())
	return err
}

func (s *Service) recordScheduled(ctx context.Context, sessionID uuid.UUID, err error) {
	if err == nil || isRefused(err) {
		s.recordOutcome(ctx, messageAction, sessionID, err)
	}
}

func refusedOrLater(session store.AgentSession, err error) (core.PromptProgress, error) {
	sessionID := session.ID.String()
	switch {
	case errors.Is(err, errFolderTaken):
		return waits(sessionID, folderTaken), nil
	case errors.Is(err, errUnknownSession):
		return core.PromptProgress{State: core.PromptFailed, Reason: sessionGone, Gone: true}, nil
	case errors.Is(err, errFull):
		return waits(sessionID, errFull.Error()), nil
	case isAway(err):
		return waitsUntilLinked(sessionID, session.NodeID), nil
	case mayWorkLater(err):
		return waits(sessionID, notReadyReason), nil
	case isRefused(err):
		return core.PromptProgress{State: core.PromptFailed, SessionID: sessionID, Reason: explain(err)}, nil
	default:
		return core.PromptProgress{}, err
	}
}

func isRefused(err error) bool {
	if _, ok := errors.AsType[*nodelink.Error](err); ok {
		return !mayWorkLater(err)
	}
	return errors.Is(err, errCannotContinue) || errors.Is(err, errWorktreeRemoved) || errors.Is(err, errNoQueue) || errors.Is(err, errOlderNode) || errors.Is(err, errNotYourAgent)
}

func (s *Service) followScheduled(ctx context.Context, runID uuid.UUID) (progress core.PromptProgress, isKnown bool, err error) {
	work, err := s.queries.GetScheduledAgentWork(ctx, runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return core.PromptProgress{}, false, nil
	}
	if err != nil {
		return core.PromptProgress{}, false, fmt.Errorf("read what became of a scheduled prompt: %w", err)
	}
	session, err := s.find(ctx, work.SessionID)
	if errors.Is(err, errUnknownSession) {
		return core.PromptProgress{}, false, nil
	}
	if err != nil {
		return core.PromptProgress{}, false, err
	}
	progress = core.PromptProgress{State: core.PromptFailed, SessionID: work.SessionID.String(), Sent: true}
	switch work.Result {
	case resultWaiting:
		progress, err = s.progressInQueue(ctx, session, runID)
	case resultWorking:
		progress = s.progressAtWork(session)
	case resultFinished:
		progress.State = core.PromptFinished
	case resultDropped:
		progress.State, progress.Reason, progress.Sent = core.PromptDropped, takenBack, false
	default:
		progress.Reason = failureOf(work.Result, session)
	}
	return progress, true, err
}

func (s *Service) progressInQueue(ctx context.Context, session store.AgentSession, runID uuid.UUID) (core.PromptProgress, error) {
	message, err := s.queries.GetAgentMessage(ctx, runID)
	if err != nil {
		return core.PromptProgress{}, fmt.Errorf("read a scheduled agent message: %w", err)
	}
	if message.Status != messageWaiting {
		return core.PromptProgress{State: core.PromptWorks, SessionID: session.ID.String()}, nil
	}
	switch {
	case !s.isLinked(session.NodeID):
		return waitsUntilLinked(session.ID.String(), session.NodeID), nil
	case isTurnOver(session) && session.QueueHeld != "":
		return waits(session.ID.String(), needsLook), nil
	default:
		return waits(session.ID.String(), stillInTurn), nil
	}
}

func (s *Service) progressAtWork(session store.AgentSession) core.PromptProgress {
	progress := core.PromptProgress{State: core.PromptWorks, SessionID: session.ID.String()}
	switch {
	case isUnlaunched(session) && !s.isLinked(session.NodeID):
		return waitsUntilLinked(progress.SessionID, session.NodeID)
	case isUnlaunched(session):
		return waits(progress.SessionID, notReadyReason)
	case session.State == stateWaiting:
		progress.Reason = needsAnswer
	}
	return progress
}

func failureOf(result string, session store.AgentSession) string {
	switch result {
	case resultUnanswered:
		return nobodyAnswered
	case resultStopped:
		return stoppedReason
	case resultLimit:
		return limitReason
	default:
		if session.Failure != "" {
			return session.Failure
		}
		return failedReason
	}
}

func (s *Service) CallOffPrompt(ctx context.Context, runID uuid.UUID, reason string) (bool, error) {
	ctx = context.WithoutCancel(ctx)
	work, err := s.queries.GetScheduledAgentWork(ctx, runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("read what became of a scheduled prompt: %w", err)
	}
	release, err := s.locks.acquire(ctx, work.SessionID)
	if err != nil {
		return false, err
	}
	defer release()
	session, err := s.find(ctx, work.SessionID)
	if errors.Is(err, errUnknownSession) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if isUnlaunched(session) {
		return true, s.neverLaunch(ctx, session, reason)
	}
	settled, err := s.queries.SettleAgentMessage(ctx, store.SettleAgentMessageParams{ID: runID, Status: messageDropped})
	if err != nil {
		return false, fmt.Errorf("take back a scheduled agent message: %w", err)
	}
	if settled == 0 {
		return false, nil
	}
	if err := s.settleScheduled(ctx, runID, resultDropped); err != nil {
		return false, err
	}
	s.announceMessages(session.ID)
	s.expectDeliveries()
	return true, nil
}

func (s *Service) noteScheduled(ctx context.Context, queries *store.Queries, runID *uuid.UUID, sessionID uuid.UUID, result string) error {
	if runID == nil {
		return nil
	}
	if err := queries.NoteScheduledAgentWork(ctx, store.NoteScheduledAgentWorkParams{SessionID: sessionID, At: s.now(), RunID: *runID, Result: result}); err != nil {
		return fmt.Errorf("note a scheduled prompt: %w", err)
	}
	return nil
}

func (s *Service) settleScheduled(ctx context.Context, runID uuid.UUID, result string) error {
	if err := s.queries.SettleScheduledAgentWork(ctx, store.SettleScheduledAgentWorkParams{RunID: runID, Result: result}); err != nil {
		return fmt.Errorf("note what became of a scheduled prompt: %w", err)
	}
	return nil
}

func (c *change) beginScheduled(ctx context.Context, messageID uuid.UUID) (bool, error) {
	begun, err := c.queries.BeginScheduledAgentWork(ctx, store.BeginScheduledAgentWorkParams{RunID: messageID, SessionID: c.session.ID, At: c.now})
	if err != nil {
		return false, fmt.Errorf("note that a scheduled prompt arrived: %w", err)
	}
	c.scheduled = c.scheduled || begun > 0
	return begun > 0, nil
}

func (c *change) endScheduled(ctx context.Context, before store.AgentSession) error {
	if !isTurnOver(c.session) || isTurnOver(before) && !c.scheduled {
		return nil
	}
	result := resultFinished
	if held := c.session.QueueHeld; held != "" {
		result = held
	}
	if !slices.Contains([]string{resultFinished, resultUnanswered, resultStopped, resultLimit}, result) {
		result = resultFailed
	}
	err := c.queries.EndScheduledAgentWork(ctx, store.EndScheduledAgentWorkParams{SessionID: c.session.ID, Result: result, IsOver: !isActive(c.session.State)})
	if err != nil {
		return fmt.Errorf("note how a scheduled turn ended: %w", err)
	}
	return nil
}

func queuedAfter(now time.Time) time.Time {
	return now.Add(-messageKeptFor)
}
