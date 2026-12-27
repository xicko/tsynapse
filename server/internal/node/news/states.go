package news

import (
	"context"
	"encoding/json"
	"slices"
	"time"
)

type states[Item any] struct {
	list      func(ctx context.Context) (page[Item], error)
	idOf      func(item Item) string
	stateOf   func(item Item) string
	describe  func(ctx context.Context, changed []Item) ([]piece, error)
	usefulFor time.Duration
	missedBy  string
	known     map[string]string
	missed    *absence
}

type absence struct {
	newestID string
	since    time.Time
}

func (s *states[Item]) read(ctx context.Context) ([]piece, error) {
	listed, err := s.list(ctx)
	if err != nil {
		return nil, err
	}
	next := map[string]string{}
	var changed []Item
	for _, item := range listed.Items {
		state := s.stateOf(item)
		if state == "" {
			continue
		}
		id := s.idOf(item)
		next[id] = state
		before, found := s.known[id]
		if found && before != state || !found && s.beganUnseen(id) {
			changed = append(changed, item)
		}
	}
	var pieces []piece
	if len(changed) > 0 {
		if pieces, err = s.describe(ctx, changed); err != nil {
			return nil, err
		}
	}
	if s.missed != nil {
		pieces = s.whatWasMissed(pieces)
	}
	s.known, s.missed = next, nil
	return pieces, nil
}

func (s *states[Item]) beganUnseen(id string) bool {
	return s.missed != nil && s.missed.newestID != "" && id > s.missed.newestID
}

func (s *states[Item]) whatWasMissed(pieces []piece) []piece {
	pieces = slices.DeleteFunc(pieces, func(one piece) bool { return !one.at.IsZero() && one.at.Before(s.missed.since) })
	for index := range pieces {
		if !pieces[index].urgent {
			pieces[index].source, pieces[index].noun = s.missedBy, "messages"
		}
	}
	return pieces
}

func (s *states[Item]) goOnAfter(latest string, now time.Time) {
	var known map[string]string
	if json.Unmarshal([]byte(latest), &known) != nil {
		return
	}
	s.known, s.missed = known, &absence{since: now.Add(-s.usefulFor)}
	for id := range known {
		s.missed.newestID = max(s.missed.newestID, id)
	}
}

func (s *states[Item]) latest() (id string, known bool) {
	if s.known == nil {
		return "", false
	}
	encoded, err := json.Marshal(s.known)
	return string(encoded), err == nil
}
