package news

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
)

const readRoute = "/devices/%s/read-messages"

type readItem struct {
	Key string `json:"key"`
	ID  string `json:"id"`
}

type readItems struct {
	Items []readItem `json:"items"`
}

type readings struct {
	*telling[string]
	board    *board
	idleTime func(ctx context.Context) (time.Duration, error)
}

func newReadings(board *board, hub *node.HubClient, idleTime func(context.Context) (time.Duration, error), logger *slog.Logger) *readings {
	ownID := whoAmI(hub)
	return readingsWith(board, idleTime, func(ctx context.Context, names []string) error {
		id, err := ownID(ctx)
		if err != nil {
			return err
		}
		return hub.Post(ctx, fmt.Sprintf(readRoute, id), itemsOf(names))
	}, logger)
}

func readingsWith(board *board, idleTime func(context.Context) (time.Duration, error), send func(context.Context, []string) error, logger *slog.Logger) *readings {
	told := newTelling(send, logger)
	told.isOver = board.shows
	return &readings{telling: told, board: board, idleTime: idleTime}
}

func (r *readings) hear(ctx context.Context, line said) {
	if line.Opened != "" {
		r.note(line.Opened)
	}
	if line.Closed != "" && r.somebodyIsHere(ctx) {
		r.note(line.Closed)
	}
}

func (r *readings) somebodyIsHere(ctx context.Context) bool {
	idleFor, err := r.idleTime(ctx)
	return err == nil && idleFor < awayAfter
}

func (r *readings) note(message string) {
	r.add(slices.DeleteFunc(r.board.read(message), isKeptHere)...)
}

func isKeptHere(name string) bool {
	return strings.HasPrefix(name, approvalMark) || strings.HasPrefix(name, arrivalMark)
}

func itemsOf(names []string) readItems {
	return readItems{Items: each(names, func(name string) readItem { return readItem{Key: name} })}
}
