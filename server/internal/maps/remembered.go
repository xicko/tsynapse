package maps

import (
	"sync"
	"time"
)

type remembered[Answer any] struct {
	now   func() time.Time
	mutex sync.Mutex
	items map[string]heard[Answer]
}

type heard[Answer any] struct {
	answer Answer
	at     time.Time
}

func newRemembered[Answer any](now func() time.Time) *remembered[Answer] {
	return &remembered[Answer]{now: now, items: map[string]heard[Answer]{}}
}

func (r *remembered[Answer]) find(key string) (Answer, bool) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	item, isKnown := r.items[key]
	return item.answer, isKnown && r.now().Sub(item.at).Abs() < rememberedFor
}

func (r *remembered[Answer]) keep(key string, answer Answer) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.items[key] = heard[Answer]{answer: answer, at: r.now()}
	if len(r.items) <= mostRemembered {
		return
	}
	oldest := key
	for name, item := range r.items {
		if item.at.Before(r.items[oldest].at) {
			oldest = name
		}
	}
	delete(r.items, oldest)
}
