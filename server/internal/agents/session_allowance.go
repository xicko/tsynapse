package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	allowanceAction       = "agent.allowance"
	removeAllowanceAction = "agent.allowance.remove"

	allowanceInterval = 30 * time.Second
	allowanceStops    = 8
)

var (
	errAllowanceUsed  = errors.New("its allowance is used up")
	errEmptyAllowance = huma.Error422UnprocessableEntity("an allowance needs a number of tokens, of minutes, or both")
)

type AgentAllowance struct {
	Tokens  int64 `json:"tokens,omitempty" minimum:"1000" maximum:"1000000000000" doc:"The session stops after this many tokens. Those that were read again from the cache do not count. They are counted about once a minute, so it can use a little more"`
	Minutes int64 `json:"minutes,omitempty" minimum:"1" maximum:"100000" doc:"The session stops after this many minutes of work. Time in which it waits for the owner or for a usage limit, or in which its computer is offline, does not count"`
}

type AgentAllowanceUse struct {
	AgentAllowance
	UsedTokens    int64 `json:"usedTokens" doc:"Since the allowance was set or began again"`
	WorkedMinutes int64 `json:"workedMinutes" doc:"Since the allowance was set or began again"`
	UsedUp        bool  `json:"usedUp" doc:"The session continues only with a message of the owner, and the allowance then begins again"`
}

type SetAgentAllowanceInput struct {
	PathInput
	Body AgentAllowance
}

func (s *Service) registerAllowance(api huma.API) {
	huma.Register(api, core.Operation("set-agent-allowance", http.MethodPut, "/agent-sessions/{sessionId}/allowance", tag, "Set how much a session may use from now on before it stops, in tokens, in minutes of work, or both", http.StatusOK), s.setAllowance)
	huma.Register(api, core.Operation("remove-agent-allowance", http.MethodDelete, "/agent-sessions/{sessionId}/allowance", tag, "Let a session work without an allowance", http.StatusNoContent), s.removeAllowance)
}

func (a AgentAllowance) isEmpty() bool {
	return a.Tokens == 0 && a.Minutes == 0
}

func (a AgentAllowance) isUsedUpBy(tokens, seconds int64) bool {
	return a.Tokens > 0 && tokens >= a.Tokens || a.Minutes > 0 && seconds >= a.Minutes*60
}

func (a AgentAllowance) set(ctx context.Context, queries *store.Queries, sessionID uuid.UUID) error {
	wanted := store.SetAgentAllowanceParams{SessionID: sessionID}
	if a.Tokens > 0 {
		wanted.Tokens = &a.Tokens
	}
	if a.Minutes > 0 {
		wanted.Minutes = &a.Minutes
	}
	if err := queries.SetAgentAllowance(ctx, wanted); err != nil {
		return fmt.Errorf("set the allowance of an agent session: %w", err)
	}
	return nil
}

func (s *Service) setAllowance(ctx context.Context, input *SetAgentAllowanceInput) (*core.Output[AgentSession], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	if input.Body.isEmpty() {
		return nil, errEmptyAllowance
	}
	session, err := s.changeAllowance(ctx, allowanceAction, sessionID, func(ctx context.Context) error { return input.Body.set(ctx, s.queries, sessionID) })
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWith(ctx, session)
}

func (s *Service) removeAllowance(ctx context.Context, input *PathInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	_, err = s.changeAllowance(ctx, removeAllowanceAction, sessionID, func(ctx context.Context) error {
		if err := s.queries.RemoveAgentAllowance(ctx, sessionID); err != nil {
			return fmt.Errorf("remove the allowance of an agent session: %w", err)
		}
		return nil
	})
	return nil, problem(err)
}

func (s *Service) changeAllowance(ctx context.Context, action string, sessionID uuid.UUID, apply func(ctx context.Context) error) (store.AgentSession, error) {
	session, err := s.find(ctx, sessionID)
	if err == nil {
		err = apply(ctx)
	}
	s.recordOutcome(ctx, action, sessionID, err)
	if err == nil {
		s.announceAllowance(sessionID)
	}
	return session, err
}

func (s *Service) announceAllowance(sessionID uuid.UUID) {
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
}

func (s *Service) allowancesOf(ctx context.Context, sessionIDs ...uuid.UUID) (map[uuid.UUID]AgentAllowanceUse, error) {
	rows, err := s.queries.ListAgentAllowances(ctx, sessionIDs)
	if err != nil {
		return nil, fmt.Errorf("list the allowances of agent sessions: %w", err)
	}
	allowances := make(map[uuid.UUID]AgentAllowanceUse, len(rows))
	for _, row := range rows {
		use := AgentAllowanceUse{UsedTokens: row.UsedTokens, WorkedMinutes: row.WorkedSeconds / 60}
		if row.Tokens != nil {
			use.Tokens = *row.Tokens
		}
		if row.Minutes != nil {
			use.Minutes = *row.Minutes
		}
		use.UsedUp = use.isUsedUpBy(row.UsedTokens, row.WorkedSeconds)
		allowances[row.SessionID] = use
	}
	return allowances, nil
}

func (s *Service) spendOn(ctx context.Context, sessionID uuid.UUID, asked request) error {
	allowances, err := s.allowancesOf(ctx, sessionID)
	if err != nil || !allowances[sessionID].UsedUp {
		return err
	}
	if !asked.renews {
		return errAllowanceUsed
	}
	if err := s.queries.RenewAgentAllowance(ctx, sessionID); err != nil {
		return fmt.Errorf("let the allowance of an agent session begin again: %w", err)
	}
	s.announceAllowance(sessionID)
	return nil
}

func (s *Service) keepAllowances(ctx context.Context) {
	ticker := time.NewTicker(allowanceInterval)
	defer ticker.Stop()
	looked := s.now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		now := s.now()
		passed := min(now.Sub(looked), 2*allowanceInterval)
		looked = now
		if err := s.watchAllowances(ctx, passed); err != nil && ctx.Err() == nil {
			s.logger.Error("watch the allowances of agent sessions", "error", err)
		}
	}
}

func (s *Service) watchAllowances(ctx context.Context, passed time.Duration) error {
	rows, err := s.queries.ListAgentSessionsOnAllowance(ctx)
	if err != nil {
		return fmt.Errorf("list the agent sessions with an allowance: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	sessionIDs, working := make([]uuid.UUID, 0, len(rows)), []uuid.UUID{}
	paused := s.pausedNodes(ctx)
	for _, row := range rows {
		sessionIDs = append(sessionIDs, row.AgentSession.ID)
		if s.isAtWork(row.AgentSession, paused) {
			working = append(working, row.AgentSession.ID)
		}
	}
	before, err := s.allowancesOf(ctx, sessionIDs...)
	if err != nil {
		return err
	}
	if err := s.queries.AddWorkToAgentAllowances(ctx, store.AddWorkToAgentAllowancesParams{Seconds: int64(passed / time.Second), SessionIds: working}); err != nil {
		return fmt.Errorf("count the work of agent sessions: %w", err)
	}
	after, err := s.allowancesOf(ctx, sessionIDs...)
	if err != nil {
		return err
	}
	group := errgroup.Group{}
	group.SetLimit(allowanceStops)
	for sessionID, use := range after {
		switch {
		case use.UsedUp:
			group.Go(func() error { return s.stopUsedUp(ctx, sessionID) })
		case use.WorkedMinutes != before[sessionID].WorkedMinutes:
			s.announceAllowance(sessionID)
		}
	}
	return group.Wait()
}

func (s *Service) isAtWork(session store.AgentSession, paused []string) bool {
	return (session.State == stateStarting || session.State == stateWorking) && !isUnlaunched(session) && !isHeld(session, s.now()) &&
		s.isLinked(session.NodeID) && !slices.Contains(paused, session.NodeID)
}

func (s *Service) stopUsedUp(ctx context.Context, sessionID uuid.UUID) error {
	waiting, cancel := context.WithTimeout(ctx, finishTimeout)
	defer cancel()
	release, err := s.locks.acquire(waiting, sessionID)
	if err != nil {
		return nil
	}
	defer release()
	allowances, err := s.allowancesOf(ctx, sessionID)
	if err != nil || !allowances[sessionID].UsedUp {
		return err
	}
	err = s.endSession(ctx, sessionID, halt{detail: errAllowanceUsed.Error(), byAllowance: true})
	s.recordOutcome(ctx, stopAction, sessionID, err)
	if errors.Is(err, errUnknownSession) {
		return nil
	}
	return err
}
