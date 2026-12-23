package news

import "context"

type states[Item any] struct {
	list     func(ctx context.Context) (page[Item], error)
	idOf     func(item Item) string
	stateOf  func(item Item) string
	describe func(ctx context.Context, changed []Item) ([]piece, error)
	known    map[string]string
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
		if before, found := s.known[id]; found && before != state {
			changed = append(changed, item)
		}
	}
	var pieces []piece
	if len(changed) > 0 {
		if pieces, err = s.describe(ctx, changed); err != nil {
			return nil, err
		}
	}
	s.known = next
	return pieces, nil
}
