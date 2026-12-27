package news

import (
	"context"
	"fmt"
	"time"
)

type position struct {
	ids    map[string]bool
	oldest string
	latest string
}

type feed[Item any] struct {
	list      func(ctx context.Context) (page[Item], error)
	idOf      func(item Item) string
	describe  func(ctx context.Context, items []Item) ([]piece, error)
	usefulFor time.Duration
	repeats   bool
	known     *position
}

func (f *feed[Item]) read(ctx context.Context) ([]piece, error) {
	listed, err := f.list(ctx)
	if err != nil {
		return nil, err
	}
	next := &position{ids: map[string]bool{}}
	if f.known != nil {
		next.latest = f.known.latest
	}
	var fresh []Item
	for _, item := range listed.Items {
		id := f.idOf(item)
		next.ids[id] = true
		next.latest = max(next.latest, id)
		if listed.NextCursor != "" {
			next.oldest = id
		}
		if f.known != nil && id > f.known.oldest && !f.known.ids[id] {
			fresh = append(fresh, item)
		}
	}
	var pieces []piece
	if len(fresh) > 0 {
		if pieces, err = f.describe(ctx, fresh); err != nil {
			return nil, err
		}
		if listed.NextCursor != "" && len(fresh) == len(listed.Items) {
			pieces = uncounted(ctx, pieces)
		}
	}
	f.known = next
	return pieces, nil
}

func (f *feed[Item]) goOnAfter(latest string, now time.Time) {
	f.known = &position{latest: latest}
	if !f.repeats {
		f.known.oldest = max(latest, idsFrom(now.Add(-f.usefulFor)))
	}
}

func (f *feed[Item]) latest() (id string, known bool) {
	if f.known == nil {
		return "", false
	}
	return f.known.latest, true
}

func idsFrom(moment time.Time) string {
	milliseconds := moment.UnixMilli()
	return fmt.Sprintf("%08x-%04x", milliseconds>>16, milliseconds&0xffff)
}
