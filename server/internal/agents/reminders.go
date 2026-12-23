package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
)

const (
	firstReminder    = 10 * time.Minute
	secondReminder   = time.Hour
	noReminderBefore = time.Minute
)

func reminderDue(asked store.AgentApproval, now time.Time) int32 {
	switch waited := now.Sub(asked.CreatedAt); {
	case waited >= secondReminder:
		return 2
	case waited >= firstReminder:
		return 1
	default:
		return 0
	}
}

func (s *Service) remindOfWaiting(ctx context.Context) error {
	now := s.now()
	forgotten, err := s.queries.ListForgottenAgentApprovals(ctx, store.ListForgottenAgentApprovalsParams{
		ExpiresAfter:      now.Add(noReminderBefore),
		AskedBeforeFirst:  now.Add(-firstReminder),
		AskedBeforeSecond: now.Add(-secondReminder),
	})
	if err != nil {
		return fmt.Errorf("list agent approvals without an answer: %w", err)
	}
	var failures []error
	for _, approval := range forgotten {
		if err := s.remind(ctx, approval); err != nil {
			failures = append(failures, fmt.Errorf("remind of approval %s: %w", approval.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) remind(ctx context.Context, asked store.AgentApproval) error {
	_, err := s.change(ctx, asked.SessionID, func(ctx context.Context, made *change) error {
		current, err := made.queries.GetAgentApproval(ctx, asked.ID)
		if err != nil {
			return fmt.Errorf("read an agent approval: %w", err)
		}
		due := reminderDue(current, made.now)
		waits := s.waiters.present(waiting{nodeID: made.session.NodeID, approvalID: current.ID})
		if current.Status != statusPending || current.Reminded >= due || !waits {
			return nil
		}
		reminded, err := made.queries.RemindOfAgentApproval(ctx, store.RemindOfAgentApprovalParams{ID: current.ID, Reminded: due})
		if err != nil {
			return fmt.Errorf("note a reminder: %w", err)
		}
		made.reminded = &reminded
		return nil
	})
	return err
}
