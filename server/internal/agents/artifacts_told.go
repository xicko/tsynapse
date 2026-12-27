package agents

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	reviewKey       = "artifacts"
	remindAfter     = 4 * time.Hour
	dayBegins       = 9
	dayEnds         = 21
	namedInReminder = 3
	showsArtifacts  = "artifacts"
	showsReview     = "review"
)

func toReviewWords(kinds []string) string {
	what := "thing"
	if distinct := slices.Compact(slices.Sorted(slices.Values(kinds))); len(distinct) == 1 {
		what = distinct[0]
	}
	if len(kinds) != 1 {
		what += "s"
	}
	return fmt.Sprintf("%d %s to review", len(kinds), what)
}

func (s *Service) leftWords(ctx context.Context, session store.AgentSession) string {
	now := s.now()
	kinds, err := s.queries.TellAgentArtifacts(ctx, store.TellAgentArtifactsParams{SessionID: session.ID, Now: &now})
	if err != nil {
		s.logger.Error("note that the owner hears of what an agent left", "session", session.ID, "error", err)
		return ""
	}
	if len(kinds) == 0 {
		return ""
	}
	return toReviewWords(kinds)
}

func (s *Service) remindOfArtifacts(ctx context.Context) error {
	zone, _, err := s.morningSettings(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	if hour := now.In(zone).Hour(); hour < dayBegins || hour >= dayEnds {
		return nil
	}
	isOverdue, err := s.queries.IsAgentArtifactOverdue(ctx, now.Add(-remindAfter))
	if err != nil {
		return fmt.Errorf("look whether something waits for long: %w", err)
	}
	if !isOverdue {
		return nil
	}
	waiting, err := s.queries.ListAgentArtifactsWaiting(ctx)
	if err != nil {
		return fmt.Errorf("find what nobody has opened: %w", err)
	}
	ids, kinds, titles := make([]uuid.UUID, 0, len(waiting)), make([]string, 0, len(waiting)), make([]string, 0, namedInReminder+1)
	for index, one := range waiting {
		ids, kinds = append(ids, one.ID), append(kinds, one.Kind)
		if index < namedInReminder {
			titles = append(titles, one.Title)
		}
	}
	if more := len(waiting) - namedInReminder; more > 0 {
		titles = append(titles, fmt.Sprintf("%d more", more))
	}
	err = s.push.Send(ctx, core.Message{
		Title: toReviewWords(kinds), Body: shortened(strings.Join(titles, ", "), pushLimit), Category: pushCategory, Key: reviewKey,
		Data: map[string]string{"shows": showsReview}, OnlyPushed: true, Quiet: true,
	})
	if err != nil {
		return fmt.Errorf("remind of what nobody has opened: %w", err)
	}
	if err := s.queries.NoteReminderOfAgentArtifacts(ctx, store.NoteReminderOfAgentArtifactsParams{Now: &now, Ids: ids}); err != nil {
		return fmt.Errorf("note a reminder of what nobody has opened: %w", err)
	}
	return nil
}

func (s *Service) wereReviewed(ctx context.Context, sessionIDs []uuid.UUID) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	slices.SortFunc(sessionIDs, func(one, other uuid.UUID) int { return strings.Compare(one.String(), other.String()) })
	for _, sessionID := range slices.Compact(sessionIDs) {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
		s.events.Publish(events.AgentArtifactsUpdated, events.AgentArtifactsData{SessionID: sessionID.String()})
	}
	isAny, err := s.queries.IsAnyAgentArtifactToReview(ctx)
	if err != nil {
		return fmt.Errorf("look whether anything is still to review: %w", err)
	}
	if !isAny {
		s.push.Withdraw(reviewKey)
	}
	return nil
}
