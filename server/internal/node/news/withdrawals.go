package news

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	mostPages   = 20
	namesInLine = 50
)

type withdrawals struct {
	hub      hub
	withdraw func(items []withdrawal)
	newestID string
	isKnown  bool
}

func (w *withdrawals) read(ctx context.Context) ([]piece, error) {
	found, err := w.sinceLast(ctx)
	if errors.Is(err, node.ErrUnknownPath) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if w.isKnown && len(found) > 0 {
		w.withdraw(found)
	}
	if len(found) > 0 {
		w.newestID = found[0].ID
	}
	w.isKnown = true
	return nil, nil
}

func (w *withdrawals) sinceLast(ctx context.Context) ([]withdrawal, error) {
	var found []withdrawal
	query := newestItems()
	for range mostPages {
		listed, err := list[withdrawal](w.hub, "/withdrawn-messages", query)(ctx)
		if err != nil {
			return nil, err
		}
		for _, item := range listed.Items {
			if item.ID <= w.newestID {
				return found, nil
			}
			found = append(found, item)
		}
		if listed.NextCursor == "" || !w.isKnown {
			break
		}
		query = url.Values{"limit": {newest}, "cursor": {listed.NextCursor}}
	}
	return found, nil
}

func (w *withdrawals) goOnAfter(newestID string, _ time.Time) {
	w.newestID, w.isKnown = newestID, true
}

func (w *withdrawals) latest() (id string, known bool) {
	return w.newestID, w.isKnown
}
