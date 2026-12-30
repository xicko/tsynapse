package agents

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	yesKeptFor = 10 * time.Minute

	closedUnanswered = "The request to the owner was closed without an answer: "

	errRuleGone     = crewRefusalError("The owner took the permission back before the worker started.")
	errOtherProject = crewRefusalError("The agent that asked for it belongs to another project now.")
	errManagerEnded = crewRefusalError("The owner stopped the manager before the worker started.")
)

func (s *Service) startAnsweredWorkers(ctx context.Context) error {
	answered, err := s.queries.ListAnsweredAgentWorkerStarts(ctx)
	if err != nil {
		return fmt.Errorf("list the workers that the owner answered about: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, row := range answered {
		group.Go(func() error {
			if err := s.settleStart(context.WithoutCancel(ctx), row.AgentWorkerStart, row.AgentApproval); err != nil {
				return fmt.Errorf("settle the start %s of a worker: %w", row.AgentWorkerStart.ID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *Service) settleStart(ctx context.Context, start store.AgentWorkerStart, approval store.AgentApproval) error {
	name, computer, err := s.whoWaits(ctx, start, approval)
	if err != nil {
		return err
	}
	reason := whyNotAnswered(approval, computer)
	if approval.Status == statusAllowed {
		worker, err := s.startAfterYes(ctx, start, approval)
		switch {
		case err == nil:
			return s.noteBegun(ctx, start, worker)
		case s.mayStillStart(approval, err):
			return nil
		}
		var isKnown bool
		if reason, isKnown = whyCrewFailed(err); !isKnown {
			s.logger.Error("start a worker that the owner allowed", "start", start.ID, "error", err)
			reason = "The hub could not start it."
		}
	}
	return s.endStart(ctx, start, approval, unstarted(name, computer, reason))
}

func whyNotAnswered(approval store.AgentApproval, computer string) string {
	switch {
	case isNo(approval) && approval.Status == statusDenied && approval.Reason != "":
		return whyNoWorkers(approval, computer) + reasonOfNo + shorten.Line(approval.Reason, detailLimit) + "." + doNotAskAgain
	case isNo(approval):
		return whyNoWorkers(approval, computer) + doNotAskAgain
	default:
		return closedUnanswered + shorten.Line(approval.Reason, detailLimit) + "."
	}
}

func (s *Service) mayStillStart(approval store.AgentApproval, problem error) bool {
	if approval.DecidedAt == nil || s.now().Sub(*approval.DecidedAt) >= yesKeptFor {
		return false
	}
	return isAway(problem) || mayWorkLater(problem)
}

func (s *Service) startAfterYes(ctx context.Context, start store.AgentWorkerStart, approval store.AgentApproval) (store.AgentSession, error) {
	asked, err := workerOf(approval)
	if err != nil {
		return store.AgentSession{}, err
	}
	wanted, err := wantedIn(start)
	if err != nil {
		return store.AgentSession{}, err
	}
	asker, err := s.find(ctx, approval.SessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	if asker.ProjectID == nil || *asker.ProjectID != asked.ProjectID {
		return store.AgentSession{}, errOtherProject
	}
	manager, err := s.leaderOf(ctx, asker)
	if err != nil {
		return store.AgentSession{}, err
	}
	if manager.session.State == stateStopped {
		return store.AgentSession{}, errManagerEnded
	}
	if !s.isReady(asked.NodeID) {
		return store.AgentSession{}, nodelink.ErrDisconnected
	}
	key := start.ID.String()
	made, err := s.earlier(ctx, order{caller: askerOfWorkers(manager.session), key: key})
	if err != nil {
		return store.AgentSession{}, err
	}
	if len(made) > 0 {
		return s.openWorker(ctx, made[0].ID, s.computer(ctx, asked.NodeID))
	}
	var ruleID *uuid.UUID
	if asked.NodeID != manager.session.NodeID {
		if ruleID, err = s.useWorkerRule(ctx, asked.ProjectID, asked.NodeID); err != nil {
			return store.AgentSession{}, err
		}
		if ruleID == nil {
			return store.AgentSession{}, errRuleGone
		}
	}
	place, err := s.placeFor(ctx, manager, wanted, start.Provider)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer place.release()
	return s.begin(ctx, manager, wanted, start.Provider, place, begunWorker{key: key, ruleID: ruleID})
}

func (s *Service) noteBegun(ctx context.Context, start store.AgentWorkerStart, worker store.AgentSession) error {
	id, err := newNoteID()
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		if err := queries.SettleAgentWorkerStart(ctx, store.SettleAgentWorkerStartParams{ID: start.ID, At: s.now()}); err != nil {
			return err
		}
		if worker.State == stateIdle {
			return nil
		}
		return queries.AddAgentCrewNote(ctx, store.AddAgentCrewNoteParams{ID: id, WorkerID: worker.ID, Kind: noteBegun, At: s.now()})
	})
	if err != nil {
		return fmt.Errorf("note that a worker started after the yes of the owner: %w", err)
	}
	s.tellOfStart(worker.ProjectID)
	return nil
}

func (s *Service) endStart(ctx context.Context, start store.AgentWorkerStart, approval store.AgentApproval, outcome string) error {
	err := s.queries.SettleAgentWorkerStart(ctx, store.SettleAgentWorkerStartParams{ID: start.ID, Outcome: outcome, At: s.now()})
	if err != nil {
		return fmt.Errorf("note why a worker did not start: %w", err)
	}
	session, err := s.find(ctx, approval.SessionID)
	if errors.Is(err, errUnknownSession) {
		return nil
	}
	if err != nil {
		return err
	}
	s.tellOfStart(session.ProjectID)
	return nil
}

func (s *Service) tellOfStart(projectID *uuid.UUID) {
	if projectID != nil {
		s.crew.ring(*projectID)
	}
	s.expectDeliveries()
}

func (s *Service) noteRuleUsed(ctx context.Context, ruleID *uuid.UUID, workerID uuid.UUID) {
	if ruleID != nil {
		s.record(ctx, startByRuleAction, strings.Join([]string{ruleID.String(), workerID.String()}, " "), core.Succeeded)
	}
}
