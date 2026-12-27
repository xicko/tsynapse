package notifications

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	longestChatLine = 500
	countAtTheEnd   = `\s*\([0-9]+\s[^()]*\)$`
)

type ChatLine struct {
	ID       string    `json:"id" format:"uuid"`
	Sender   string    `json:"sender,omitempty"`
	Body     string    `json:"body" doc:"At most 500 characters"`
	PostedAt time.Time `json:"postedAt"`
}

type Chat struct {
	Items []ChatLine `json:"items" nullable:"false" doc:"The last ones, the newest at the end. Empty when its device does not say what belongs together"`
}

func (s *Service) chat(ctx context.Context, input *PathInput) (*core.Output[Chat], error) {
	id, err := uuid.Parse(input.NotificationID)
	if err != nil {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	rows, err := s.queries.ListChatLines(ctx, store.ListChatLinesParams{ID: id, CountAtTheEnd: countAtTheEnd, RowLimit: mostLines})
	if err != nil {
		return nil, fmt.Errorf("list the lines of a chat: %w", err)
	}
	chat := Chat{Items: make([]ChatLine, 0, len(rows))}
	for _, row := range slices.Backward(rows) {
		sender := strings.TrimPrefix(row.Title, row.Conversation+": ")
		chat.Items = append(chat.Items, ChatLine{ID: row.ID.String(), Sender: sender, Body: shorten.To(row.Body, longestChatLine), PostedAt: row.PostedAt})
	}
	return &core.Output[Chat]{Body: chat}, nil
}

func (s *Service) registerChat(api huma.API) {
	huma.Register(api, core.Operation("get-notification-chat", http.MethodGet, "/notifications/{notificationId}/chat", tag, "Read the last messages of the chat that a notification belongs to", http.StatusOK), s.chat)
}
