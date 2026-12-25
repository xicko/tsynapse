package news

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
)

type announcement struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	Category    string    `json:"category"`
	Data        About     `json:"data"`
	AnnouncedAt time.Time `json:"announcedAt"`
}

func (r *reader) announcements() source {
	announced := list[announcement](r.hub, "/announcements", newestItems())
	return &feed[announcement]{
		list: func(ctx context.Context) (page[announcement], error) {
			listed, err := announced(ctx)
			if errors.Is(err, node.ErrUnknownPath) {
				return page[announcement]{}, nil
			}
			return listed, err
		},
		idOf: func(item announcement) string { return item.ID },
		describe: func(_ context.Context, items []announcement) ([]piece, error) {
			slices.Reverse(items)
			return each(items, func(item announcement) piece {
				about := item.Data
				about.Category = item.Category
				return piece{
					Message: Message{Title: item.Title, Body: item.Body, About: about},
					mark:    mark{name: item.Key, at: item.AnnouncedAt},
				}
			}), nil
		},
		usefulFor: aWeek,
	}
}
