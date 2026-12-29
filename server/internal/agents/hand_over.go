package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	begunByHandOver  = "hand_over"
	handOverAction   = "agent.hand_over"
	handOverPrompt   = "hand_over"
	worthHandingOver = 10 * time.Minute
	handOversFor     = 24 * time.Hour
	handOversADay    = 3
	fullyUsed        = 100

	ownerGoesOn = "the owner continued the session before"
)

type heir struct {
	rule        store.AgentHandOverRule
	policy      string
	planFirst   bool
	attachments []uuid.UUID
}

func (s *Service) handOver(ctx context.Context) error {
	sessions, err := s.queries.ListLimitedAgentSessions(ctx, s.now().Add(worthHandingOver))
	if err != nil {
		return fmt.Errorf("list the agents at their usage limit: %w", err)
	}
	if len(sessions) == 0 || !s.agentsGoOn(ctx) {
		return nil
	}
	var failures []error
	for _, session := range sessions {
		if err := s.handOne(context.WithoutCancel(ctx), session); err != nil && !errors.Is(err, errUnknownSession) {
			failures = append(failures, fmt.Errorf("hand over session %s: %w", session.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) mayHandOver(ctx context.Context, session store.AgentSession) bool {
	if session.ContinueAt.Sub(s.now()) <= worthHandingOver || !s.agentsGoOn(ctx) {
		return false
	}
	_, isWanted, err := s.ruleFor(ctx, session)
	if err != nil {
		s.logger.Error("read whether an agent hands over", "session", session.ID, "error", err)
	}
	return isWanted
}

func (s *Service) handOne(ctx context.Context, session store.AgentSession) error {
	rule, isWanted, err := s.ruleFor(ctx, session)
	if err != nil || !isWanted {
		return err
	}
	if !s.isStillWanted(session) {
		return s.continueNever(ctx, session.ID, notAllowedReason)
	}
	next, isPossible, err := s.heirOf(ctx, session, rule)
	if err != nil {
		return err
	}
	if !isPossible {
		s.tellLimit(ctx, session)
		return nil
	}
	created, err := s.handTo(ctx, session, next)
	if errors.Is(err, errAttachmentGone) {
		next.attachments = []uuid.UUID{}
		created, err = s.handTo(ctx, session, next)
	}
	switch {
	case errors.Is(err, errFolderTaken):
		s.tellLimit(ctx, session)
		return nil
	case errors.Is(err, errChanged):
		return nil
	case err != nil:
		return err
	}
	s.record(ctx, handOverAction, created.ID.String(), core.Succeeded)
	return s.openLate(ctx, created.ID)
}

func (s *Service) tellLimit(ctx context.Context, session store.AgentSession) {
	if s.limitPushes.isNews(session, *session.ContinueAt) {
		s.pushOutcome(ctx, session, limitOutcome(*session.ContinueAt, s.now()))
	}
}

func (s *Service) heirOf(ctx context.Context, session store.AgentSession, rule store.AgentHandOverRule) (next heir, isPossible bool, err error) {
	if !s.isReady(session.NodeID) || !s.isCareful(session.NodeID) || session.WorktreeRemoved {
		return heir{}, false, nil
	}
	count, err := s.countHandOvers(ctx, session)
	if err != nil || count >= handOversADay {
		return heir{}, false, err
	}
	isLimited, err := s.queries.HasLimitedAgentSession(ctx, store.HasLimitedAgentSessionParams{NodeID: session.NodeID, Provider: rule.Target, Now: s.now()})
	if err != nil {
		return heir{}, false, fmt.Errorf("look for a usage limit of the other agent: %w", err)
	}
	target, isUsable := s.usable(ctx, session.NodeID, rule.Target)
	next = heir{
		rule: rule, policy: narrower(session.ApprovalPolicy, rule.ApprovalPolicy), planFirst: session.Plan == planWanted,
		attachments: append([]uuid.UUID{}, session.Attachments...),
	}
	if next.planFirst && (next.policy == readOnlyPolicy || !target.Plans) {
		return heir{}, false, nil
	}
	return next, isUsable && !isLimited, nil
}

func (s *Service) countHandOvers(ctx context.Context, session store.AgentSession) (int64, error) {
	if session.ChainID == nil {
		return 0, nil
	}
	count, err := s.queries.CountAgentHandOvers(ctx, store.CountAgentHandOversParams{ChainID: session.ChainID, After: s.now().Add(-handOversFor)})
	if err != nil {
		return 0, fmt.Errorf("count how often a task was handed over: %w", err)
	}
	return count, nil
}

func (s *Service) usable(ctx context.Context, nodeID, name string) (nodelink.AgentProvider, bool) {
	var answer nodelink.AgentProviders
	if err := s.call(ctx, listTimeout, nodeID, nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
		return nodelink.AgentProvider{}, false
	}
	index := slices.IndexFunc(answer.Providers, func(provider nodelink.AgentProvider) bool { return provider.Name == name })
	if index < 0 {
		return nodelink.AgentProvider{}, false
	}
	provider := answer.Providers[index]
	return provider, provider.Problem == "" && !s.isUsedUp(provider)
}

func (s *Service) isUsedUp(provider nodelink.AgentProvider) bool {
	return slices.ContainsFunc(provider.Limits, func(limit nodelink.AgentLimit) bool {
		return limit.Used >= fullyUsed && (limit.ResetsAt == nil || limit.ResetsAt.After(s.now()))
	})
}

func (s *Service) handTo(ctx context.Context, session store.AgentSession, next heir) (store.AgentSession, error) {
	if next.policy != readOnlyPolicy {
		release, err := s.holdFolderOf(ctx, session)
		if err != nil {
			return store.AgentSession{}, err
		}
		defer release()
	}
	release, err := s.locks.acquire(ctx, session.ID)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer release()
	var created store.AgentSession
	_, err = s.change(ctx, session.ID, func(ctx context.Context, made *change) error {
		if made.session.Run != session.Run || made.session.Continues != continuesLimit || !sameMoment(made.session.ContinueAt, session.ContinueAt) {
			return errChanged
		}
		created, err = made.handTo(ctx, next)
		if err != nil {
			return err
		}
		return s.attach(ctx, made.queries, created.ID, created.Attachments)
	})
	if err != nil {
		return store.AgentSession{}, err
	}
	if err := s.rearrange(ctx); err != nil {
		return store.AgentSession{}, err
	}
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: created.ID.String()})
	return created, nil
}

func (c *change) handTo(ctx context.Context, next heir) (store.AgentSession, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("create a session id: %w", err)
	}
	title, plan, folder := c.session.Title, "", workFolder(c.session)
	switch {
	case c.session.IsQuestion:
		folder = ""
	case title == usualTitle(c.session):
		title = ""
	}
	if next.planFirst {
		plan = planWanted
	}
	_, err = c.queries.CreateAgentSession(ctx, store.CreateAgentSessionParams{
		ID: id, NodeID: c.session.NodeID, Provider: next.rule.Target, Directory: folder,
		Title: titleFor(title, next.rule.Target, folder), Prompt: shortHandOver(c.session.Provider),
		Model: next.rule.Model, Effort: next.rule.Effort, ApprovalPolicy: next.policy, Plan: plan,
		CreatedBy: c.session.CreatedBy, Now: c.now, Attachments: next.attachments, BegunBy: begunByHandOver,
		ProjectID: c.session.ProjectID, ProjectChosen: c.session.ProjectChosen, IsWorker: c.session.IsWorker, WasWorker: c.session.WasWorker,
		IsQuestion: c.session.IsQuestion, AskedLogin: c.session.AskedLogin, AskedTags: c.session.AskedTags,
		TitleBy: writerOfTitle(title, c.session.TitleBy),
	})
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("store the session of the next agent: %w", err)
	}
	if err := c.queries.InheritAgentAllowance(ctx, store.InheritAgentAllowanceParams{HeirID: id, SessionID: c.session.ID}); err != nil {
		return store.AgentSession{}, fmt.Errorf("give the next agent what is left of the allowance: %w", err)
	}
	chainID := c.session.ID
	if c.session.ChainID != nil {
		chainID = *c.session.ChainID
	}
	created, err := c.queries.LinkAgentHeir(ctx, store.LinkAgentHeirParams{ID: id, HandedFrom: c.session.ID, ChainID: chainID})
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("link the session of the next agent: %w", err)
	}
	if err := c.queries.NoteAgentHeirAtWork(ctx, store.NoteAgentHeirAtWorkParams{SessionID: id, At: c.now}); err != nil {
		return store.AgentSession{}, fmt.Errorf("note a hand-over: %w", err)
	}
	if err := c.queries.NoteAgentHandOver(ctx, store.NoteAgentHandOverParams{ID: c.session.ID, HandedFor: *c.session.ContinueAt, ChainID: chainID}); err != nil {
		return store.AgentSession{}, fmt.Errorf("note who took over a session: %w", err)
	}
	if err := c.loseHelpers(ctx, fmt.Sprintf("handed over to %s", nameOf(next.rule.Target))); err != nil {
		return store.AgentSession{}, err
	}
	c.restHandedOver(nameOf(next.rule.Target))
	return created, nil
}

func (c *change) restHandedOver(name string) {
	c.session.Run++
	c.session.AgentIdle, c.session.Background = true, 0
	c.session.QueueHeld = heldLimit
	c.note(stateIdle, "", fmt.Sprintf("handed over to %s", name))
	c.outcome = outcome{text: handedOverOutcome, then: wording.Say("because the usage limit is reached. %s continues the task", name)}
}

func (s *Service) standDown(ctx context.Context, next store.AgentSession) (isFree bool, err error) {
	if next.HandedFrom == nil {
		return true, nil
	}
	before, err := s.find(ctx, *next.HandedFrom)
	if errors.Is(err, errUnknownSession) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if !isResting(before.State) {
		return false, s.neverLaunch(ctx, next, ownerGoesOn)
	}
	return s.stopRun(ctx, before), nil
}
