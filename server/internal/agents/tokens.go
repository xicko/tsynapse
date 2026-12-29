package agents

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	tokensInterval = time.Minute
	tokensPatience = 45 * time.Second
	stillWritten   = 5 * time.Second
	worthTelling   = time.Hour
	mostCounted    = 10
	mostSpans      = 20_000
	mostTokens     = 1 << 40
)

func (s *Service) UseWeeks(weeks core.AgentWeeks) {
	s.weeks = weeks
}

func (s *Service) keepTokensCounted(ctx context.Context) {
	ticker := time.NewTicker(tokensInterval)
	defer ticker.Stop()
	for {
		var group sync.WaitGroup
		for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
			group.Go(func() {
				err := s.countTokensOn(ctx, nodeID)
				if err != nil && ctx.Err() == nil && !errors.Is(err, nodelink.ErrDisconnected) && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
					s.logger.Error("count the tokens of agent sessions", "node", nodeID, "error", err)
				}
			})
		}
		group.Wait()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) countTokensOn(ctx context.Context, nodeID string) error {
	asked := []uuid.UUID{}
	for {
		rows, err := s.queries.ListAgentSessionsToCount(ctx, store.ListAgentSessionsToCountParams{NodeID: nodeID, Asked: asked, RowLimit: mostCounted})
		if err != nil {
			return fmt.Errorf("list the sessions to count: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}
		countedAt := s.now().Add(-stillWritten)
		used, err := s.askTokens(ctx, nodeID, rows)
		if err != nil {
			return err
		}
		counted, changed := make([]uuid.UUID, 0, len(rows)), []uuid.UUID{}
		for _, row := range rows {
			isNews, err := s.keepTokens(ctx, row, used[row.ID.String()])
			if err != nil {
				return err
			}
			if isNews {
				changed = append(changed, row.ID)
			}
			counted = append(counted, row.ID)
		}
		if err := s.announceTokens(ctx, changed); err != nil {
			return err
		}
		if err := s.queries.NoteAgentTokensCounted(ctx, store.NoteAgentTokensCountedParams{CountedAt: countedAt, SessionIds: counted}); err != nil {
			return fmt.Errorf("note which sessions were counted: %w", err)
		}
		if len(rows) < mostCounted {
			return nil
		}
		asked = append(asked, counted...)
	}
}

func (s *Service) askTokens(ctx context.Context, nodeID string, rows []store.ListAgentSessionsToCountRow) (map[string][]nodelink.AgentTokensInSpan, error) {
	wanted := nodelink.AgentTokensWanted{Conversations: make([]nodelink.AgentConversation, 0, len(rows))}
	for _, row := range rows {
		conversation := nodelink.AgentConversation{SessionID: row.ID.String(), Provider: row.Provider, Conversation: row.ResumeToken, Helpers: row.Helpers}
		if row.IsFork {
			conversation.Since = &row.CreatedAt
		}
		wanted.Conversations = append(wanted.Conversations, conversation)
	}
	var told nodelink.AgentTokensUsed
	if err := s.call(ctx, tokensPatience, nodeID, nodelink.MethodAgentTokens, wanted, &told); err != nil {
		return nil, err
	}
	used := map[string][]nodelink.AgentTokensInSpan{}
	for _, conversation := range told.Conversations {
		used[conversation.SessionID] = conversation.Spans
	}
	return used, nil
}

func (s *Service) keepTokens(ctx context.Context, row store.ListAgentSessionsToCountRow, spans []nodelink.AgentTokensInSpan) (isNews bool, err error) {
	kept := store.KeepAgentTokensParams{SessionID: row.ID, Conversation: row.ResumeToken}
	seen := map[time.Time]bool{}
	for _, span := range spans[:min(len(spans), mostSpans)] {
		at := span.At.UTC().Truncate(nodelink.TokenSpan)
		if at.After(s.now()) || seen[at] || !isCountable(span.AgentTokens) {
			continue
		}
		seen[at] = true
		kept.Ats = append(kept.Ats, at)
		kept.Inputs = append(kept.Inputs, span.Input)
		kept.CacheWrites = append(kept.CacheWrites, span.CacheWrite)
		kept.CacheReads = append(kept.CacheReads, span.CacheRead)
		kept.Outputs = append(kept.Outputs, span.Output)
	}
	if len(kept.Ats) == 0 {
		return false, nil
	}
	changed, err := s.queries.KeepAgentTokens(ctx, kept)
	if err != nil {
		return false, fmt.Errorf("keep the tokens of a session: %w", err)
	}
	return changed > 0 && s.now().Sub(row.UpdatedAt) < worthTelling, nil
}

func (s *Service) announceTokens(ctx context.Context, sessionIDs []uuid.UUID) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	sums, err := s.sumTokens(ctx, sessionIDs)
	if err != nil {
		return err
	}
	for _, sessionID := range sessionIDs {
		used := events.AgentSessionTokens(sums[sessionID])
		numbers := events.AgentSessionNumbers{Tokens: &used}
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String(), Numbers: &numbers})
	}
	return nil
}

func isCountable(used nodelink.AgentTokens) bool {
	return min(used.Input, used.CacheWrite, used.CacheRead, used.Output) >= 0 && max(used.Input, used.CacheWrite, used.CacheRead, used.Output) <= mostTokens
}

func (s *Service) tokensOf(ctx context.Context, rows []store.AgentSession) (map[uuid.UUID]AgentTokens, error) {
	return s.sumTokens(ctx, sessionIDsOf(rows))
}

func sessionIDsOf(rows []store.AgentSession) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func (s *Service) sumTokens(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]AgentTokens, error) {
	sums, err := s.queries.SumTokensOfAgentSessions(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("sum the tokens of sessions: %w", err)
	}
	used := make(map[uuid.UUID]AgentTokens, len(sums))
	for _, sum := range sums {
		used[sum.SessionID] = AgentTokens{Input: sum.Input, CacheWrite: sum.CacheWrite, CacheRead: sum.CacheRead, Output: sum.Output}
	}
	return used, nil
}
