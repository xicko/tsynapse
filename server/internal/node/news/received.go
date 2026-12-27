package news

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	receivedRoute = "/chats/%s/received"
	noteMark      = "note:"
)

type received struct {
	chatWith string
	NoteIDs  []string `json:"noteIds"`
}

func newReceived(hub *node.HubClient, logger *slog.Logger) *telling[received] {
	return newTelling(func(ctx context.Context, all []received) error {
		for _, one := range all {
			if err := hub.Put(ctx, fmt.Sprintf(receivedRoute, one.chatWith), one); err != nil {
				return err
			}
		}
		return nil
	}, logger)
}

func (t told) received() []received {
	if t.About.ChatWith == "" {
		return nil
	}
	noteIDs := each(t.marks, func(one mark) string { return strings.TrimPrefix(one.name, noteMark) })
	return each(slices.Collect(slices.Chunk(noteIDs, mostInRequest)), func(lot []string) received {
		return received{chatWith: t.About.ChatWith, NoteIDs: lot}
	})
}
