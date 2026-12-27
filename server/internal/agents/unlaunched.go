package agents

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func isUnlaunched(session store.AgentSession) bool {
	return session.BegunBy != "" && session.State == stateStarting && session.Run == 1 && session.NodeEvent == 0 && session.NodeInstance == ""
}

func (s *Service) isReady(nodeID string) bool {
	_, isCompared := s.careful.Load(nodeID)
	return isCompared && s.isLinked(nodeID)
}

func (s *Service) launchLate(ctx context.Context) error {
	sessions, err := s.queries.ListUnlaunchedAgentSessions(ctx)
	if err != nil {
		return fmt.Errorf("list agent sessions that did not start yet: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, session := range sessions {
		group.Go(func() error {
			if err := s.openLate(context.WithoutCancel(ctx), session.ID); err != nil && !errors.Is(err, errUnknownSession) {
				return fmt.Errorf("start session %s: %w", session.ID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *Service) openLate(ctx context.Context, sessionID uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil || !isUnlaunched(session) || !s.isReady(session.NodeID) {
		return err
	}
	if !s.isStillWanted(session) {
		return s.neverLaunch(ctx, session, notAllowedReason)
	}
	if isFree, err := s.standDown(ctx, session); err != nil || !isFree {
		return err
	}
	asked, problem := s.firstRequest(ctx, session)
	if problem == nil {
		asked, problem = s.carry(ctx, asked)
	}
	if problem == nil {
		_, problem = s.launch(ctx, session, asked)
	}
	if isAway(problem) || nodelink.HasCode(problem, nodelink.CodeUnavailable) {
		return nil
	}
	outcome := core.Succeeded
	if problem != nil {
		outcome = core.Failed
		_, err = s.failStart(ctx, session, problem)
	}
	s.record(ctx, startAction, sessionID.String(), outcome)
	return err
}

func (s *Service) neverLaunch(ctx context.Context, session store.AgentSession, reason string) error {
	_, err := s.change(ctx, session.ID, func(ctx context.Context, made *change) error {
		if !isUnlaunched(made.session) {
			return nil
		}
		err := made.end(ctx, stateFailed, fmt.Sprintf("not started, because %s", reason))
		made.outcome = outcome{}
		return err
	})
	if err != nil {
		return fmt.Errorf("call off the start of an agent: %w", err)
	}
	return nil
}
