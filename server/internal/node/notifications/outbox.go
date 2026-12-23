package notifications

import (
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostWaiting = 200
	longestWait = 24 * time.Hour
)

type waiting struct {
	content  nodelink.MirroredNotification
	storedAt time.Time
}

type outbox struct {
	now   func() time.Time
	added chan struct{}

	mutex   sync.Mutex
	entries []*waiting
}

func newOutbox(now func() time.Time) *outbox {
	return &outbox{now: now, added: make(chan struct{}, 1)}
}

func (o *outbox) add(content nodelink.MirroredNotification) {
	o.mutex.Lock()
	o.dropOld()
	o.entries = append(o.entries, &waiting{content: content, storedAt: o.now()})
	if len(o.entries) > mostWaiting {
		o.dropFromTheLoudestApp()
	}
	o.mutex.Unlock()
	select {
	case o.added <- struct{}{}:
	default:
	}
}

func (o *outbox) next() *waiting {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.dropOld()
	if len(o.entries) == 0 {
		return nil
	}
	return o.entries[0]
}

func (o *outbox) remove(sent *waiting) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.entries = slices.DeleteFunc(o.entries, func(entry *waiting) bool { return entry == sent })
}

func (o *outbox) moveBack(refused *waiting) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if index := slices.Index(o.entries, refused); index >= 0 {
		o.entries = append(slices.Delete(o.entries, index, index+1), refused)
	}
}

func (o *outbox) expire() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.dropOld()
}

func (o *outbox) dropFromTheLoudestApp() {
	counts := map[string]int{}
	most := 0
	for _, entry := range o.entries {
		counts[entry.content.AppID]++
		most = max(most, counts[entry.content.AppID])
	}
	oldest := slices.IndexFunc(o.entries, func(entry *waiting) bool { return counts[entry.content.AppID] == most })
	o.entries = slices.Delete(o.entries, oldest, oldest+1)
}

func (o *outbox) dropOld() {
	now := o.now()
	o.entries = slices.DeleteFunc(o.entries, func(entry *waiting) bool {
		return now.Sub(entry.storedAt).Abs() >= longestWait
	})
}
