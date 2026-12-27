package push

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

type WithdrawnMessage struct {
	ID          string    `json:"id" format:"uuid" doc:"A new one each time that the same key is withdrawn"`
	Key         string    `json:"key" doc:"The message, or the item that it showed, like note:<id>"`
	WithdrawnAt time.Time `json:"withdrawnAt"`
}

func (s *Service) withdrawOnComputers(keys []string) {
	if len(keys) == 0 {
		return
	}
	s.withdrawing.Lock()
	defer s.withdrawing.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), s.pace.storePatience)
	defer cancel()
	now := s.dependencies.Now()
	if err := s.queries.DeleteAnnouncements(ctx, store.DeleteAnnouncementsParams{Keys: keys, Now: now}); err != nil {
		s.dependencies.Logger.Warn("some messages are still listed after they were read", "count", len(keys), "error", err)
	}
	if err := s.queries.SaveWithdrawnMessages(ctx, store.SaveWithdrawnMessagesParams{Keys: keys, WithdrawnAt: now}); err != nil {
		s.dependencies.Logger.Warn("some messages stay on the computers after they were read", "count", len(keys), "error", err)
		return
	}
	s.dependencies.Events.Publish(events.MessageWithdrawn, nil)
	if err := s.queries.ForgetWithdrawnMessages(ctx, now.Add(-rememberSentFor)); err != nil {
		s.dependencies.Logger.Warn("old withdrawals of messages stay in the database", "error", err)
	}
}

func (s *Service) listWithdrawn(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[WithdrawnMessage]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListWithdrawnMessages(ctx, store.ListWithdrawnMessagesParams{Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list withdrawn messages: %w", err)
	}
	page := core.NewPage(rows, input.Limit, toWithdrawnMessage, func(row store.PushWithdrawn) uuid.UUID { return row.ID })
	return &core.Output[core.Page[WithdrawnMessage]]{Body: page}, nil
}

func toWithdrawnMessage(row store.PushWithdrawn) WithdrawnMessage {
	return WithdrawnMessage{ID: row.ID.String(), Key: row.Key, WithdrawnAt: row.WithdrawnAt}
}
