package news

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/wording"
)

type standing struct {
	State   string `json:"state"`
	Through int64  `json:"through,omitempty"`

	at     time.Time
	isRead bool
	goesOn bool
}

type look struct {
	Known map[string]standing `json:"known"`
	At    time.Time           `json:"at,omitzero"`
}

type states[Item any] struct {
	list       func(ctx context.Context) (page[Item], error)
	idOf       func(item Item) string
	standingOf func(item Item) standing
	describe   func(ctx context.Context, changed []Item) ([]piece, error)
	usefulFor  time.Duration
	missedBy   wording.Text
	last       look
	awayFrom   time.Time
}

func (s *states[Item]) read(ctx context.Context) ([]piece, error) {
	listed, err := s.list(ctx)
	if err != nil {
		return nil, err
	}
	next := look{Known: map[string]standing{}, At: s.last.At}
	var changed []Item
	for _, item := range listed.Items {
		now := s.standingOf(item)
		if now.State == "" {
			continue
		}
		if now.at.After(next.At) {
			next.At = now.at
		}
		id := s.idOf(item)
		if now.goesOn {
			next.Known[id] = s.last.Known[id]
			continue
		}
		next.Known[id] = now
		if s.isNews(id, now) {
			changed = append(changed, item)
		}
	}
	var pieces []piece
	if len(changed) > 0 {
		if pieces, err = s.describe(ctx, changed); err != nil {
			return nil, err
		}
	}
	if s.wasAway() {
		pieces = s.whatWasMissed(ctx, pieces)
	}
	s.last, s.awayFrom = next, time.Time{}
	return pieces, nil
}

func (s *states[Item]) wasAway() bool {
	return !s.awayFrom.IsZero()
}

func (s *states[Item]) isNews(id string, now standing) bool {
	before, found := s.last.Known[id]
	switch {
	case !s.wasAway():
		return found && before.State != now.State
	case now.isRead:
		return false
	case !found:
		return now.at.After(s.last.At)
	}
	return before.State != now.State || now.Through > before.Through
}

func (s *states[Item]) whatWasMissed(ctx context.Context, pieces []piece) []piece {
	pieces = slices.DeleteFunc(pieces, func(one piece) bool { return !one.at.IsZero() && one.at.Before(s.awayFrom) })
	for index := range pieces {
		pieces[index].missedBy = say(ctx, s.missedBy)
	}
	return pieces
}

func (s *states[Item]) goOnAfter(latest string, now time.Time) {
	var last look
	if json.Unmarshal([]byte(latest), &last) == nil && last.Known != nil {
		s.last, s.awayFrom = last, now.Add(-s.usefulFor)
	}
}

func (s *states[Item]) latest() (id string, known bool) {
	if s.last.Known == nil {
		return "", false
	}
	encoded, err := json.Marshal(s.last)
	return string(encoded), err == nil
}
