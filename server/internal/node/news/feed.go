package news

import "context"

type page[Item any] struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"nextCursor"`
}

type position struct {
	ids    map[string]bool
	oldest string
}

type feed[Item any] struct {
	list     func(ctx context.Context) (page[Item], error)
	idOf     func(item Item) string
	describe func(ctx context.Context, items []Item) ([]Message, error)
	known    *position
}

func (f *feed[Item]) read(ctx context.Context) ([]Message, error) {
	listed, err := f.list(ctx)
	if err != nil {
		return nil, err
	}
	next := &position{ids: map[string]bool{}}
	var fresh []Item
	for _, item := range listed.Items {
		id := f.idOf(item)
		next.ids[id] = true
		if listed.NextCursor != "" {
			next.oldest = id
		}
		if f.known != nil && id > f.known.oldest && !f.known.ids[id] {
			fresh = append(fresh, item)
		}
	}
	var messages []Message
	if len(fresh) > 0 {
		if messages, err = f.describe(ctx, fresh); err != nil {
			return nil, err
		}
	}
	f.known = next
	return messages, nil
}
