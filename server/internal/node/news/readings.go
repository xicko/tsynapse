package news

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	readRoute     = "/devices/%s/read-messages"
	mostInRequest = 100
	sendAgain     = 30 * time.Second
)

type said struct {
	Opened string `json:"opened"`
	Closed string `json:"closed"`
}

type readItem struct {
	Key string `json:"key"`
	ID  string `json:"id"`
}

type readItems struct {
	Items []readItem `json:"items"`
}

type readings struct {
	board    *board
	idleTime func(ctx context.Context) (time.Duration, error)
	send     func(ctx context.Context, items readItems) error
	logger   *slog.Logger

	wake    chan struct{}
	mutex   sync.Mutex
	waiting []string
}

func newReadings(board *board, hub *node.HubClient, idleTime func(context.Context) (time.Duration, error), logger *slog.Logger) *readings {
	ownID := whoAmI(hub)
	send := func(ctx context.Context, items readItems) error {
		id, err := ownID(ctx)
		if err != nil {
			return err
		}
		return hub.Post(ctx, fmt.Sprintf(readRoute, id), items)
	}
	return &readings{board: board, idleTime: idleTime, send: send, logger: logger, wake: make(chan struct{}, 1)}
}

func (r *readings) listen(ctx context.Context, input io.Reader) {
	for lines := bufio.NewScanner(input); lines.Scan(); {
		var line said
		if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
			r.logger.Warn("the app said something unreadable")
			continue
		}
		if line.Opened != "" {
			r.note(line.Opened)
		}
		if line.Closed != "" && r.somebodyIsHere(ctx) {
			r.note(line.Closed)
		}
	}
	_, _ = io.Copy(io.Discard, input)
}

func (r *readings) somebodyIsHere(ctx context.Context) bool {
	idleFor, err := r.idleTime(ctx)
	return err == nil && idleFor < awayAfter
}

func (r *readings) note(message string) {
	names := slices.DeleteFunc(r.board.read(message), isKeptHere)
	if len(names) == 0 {
		return
	}
	r.mutex.Lock()
	r.waiting = append(r.waiting, names...)
	r.waiting = slices.Delete(r.waiting, 0, max(0, len(r.waiting)-mostShown))
	r.mutex.Unlock()
	r.ring()
}

func isKeptHere(name string) bool {
	return strings.HasPrefix(name, approvalMark) || strings.HasPrefix(name, arrivalMark)
}

func (r *readings) ring() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *readings) run(ctx context.Context) error {
	r.ring()
	for {
		if err := wait(ctx, r.wake); err != nil {
			return err
		}
		for lot := r.next(); len(lot) > 0; lot = r.next() {
			err := r.send(ctx, itemsOf(lot))
			if errors.Is(err, node.ErrUnknownPath) {
				err = nil
			}
			if err != nil {
				r.logger.Debug("the hub does not know yet what was read here", "error", err)
				time.AfterFunc(sendAgain, r.ring)
				break
			}
			r.done(len(lot))
		}
	}
}

func (r *readings) next() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.waiting = slices.DeleteFunc(r.waiting, r.board.shows)
	return slices.Clone(r.waiting[:min(len(r.waiting), mostInRequest)])
}

func (r *readings) done(count int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.waiting = slices.Delete(r.waiting, 0, min(count, len(r.waiting)))
}

func itemsOf(names []string) readItems {
	return readItems{Items: each(names, func(name string) readItem { return readItem{Key: name} })}
}
