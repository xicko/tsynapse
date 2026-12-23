package notifications

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestWait = 14 * 24 * time.Hour
	mostBytes   = 16 << 20
	entryCost   = 200
	fairShare   = 64 << 10

	mostAtOnceOfApp   = 200
	betweenTurnsOfApp = 2 * time.Second

	mostInBatch      = 100
	mostBytesInBatch = 256 << 10
)

type waiting struct {
	content  nodelink.MirroredNotification
	storedAt time.Time
	size     int
	hub      string
	queue    string
	sequence int64
	saved    bool
}

func newWaiting(content nodelink.MirroredNotification, storedAt time.Time) (*waiting, error) {
	encoded, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("encode a notification: %w", err)
	}
	return &waiting{content: content, storedAt: storedAt, size: len(encoded) + entryCost}, nil
}

type outbox struct {
	now    func() time.Time
	logger *slog.Logger
	added  chan struct{}

	mutex    sync.Mutex
	entries  []*waiting
	bytes    int
	bytesOf  map[string]int
	paces    map[string]*rate.Limiter
	hub      string
	queue    string
	sequence int64
	leftOut  int64
	disk     disk
}

func newOutbox(now func() time.Time, logger *slog.Logger) *outbox {
	return &outbox{
		now: now, logger: logger, added: make(chan struct{}, 1),
		bytesOf: map[string]int{}, paces: map[string]*rate.Limiter{}, queue: uuid.NewString(), disk: newDisk(),
	}
}

func (o *outbox) add(content nodelink.MirroredNotification) {
	entry, err := newWaiting(content, o.now())
	if err != nil {
		o.logger.Warn("a notification cannot be sent", "error", err)
		return
	}
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.dropOld()
	if o.isInALoop(content.AppID) {
		o.dropOldest(func(earlier *waiting) bool { return earlier.content.AppID == content.AppID })
	}
	o.append(entry)
	o.makeRoom()
	o.saveSoon()
	signal(o.added)
}

func (o *outbox) batch(most int) nodelink.MirrorBatch {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.dropOld()
	if len(o.entries) == 0 {
		return nodelink.MirrorBatch{QueueID: o.queue, MirrorReport: nodelink.MirrorReport{LeftOut: o.leftOut}}
	}
	oldest := o.entries[0]
	batch := nodelink.MirrorBatch{QueueID: oldest.queue, MirrorReport: nodelink.MirrorReport{WaitingSince: &oldest.storedAt}}
	if oldest.queue == o.queue {
		batch.LeftOut = o.leftOut
	}
	size := 0
	for _, entry := range o.entries {
		size += entry.size
		tooLarge := len(batch.Items) > 0 && size > mostBytesInBatch
		if len(batch.Items) == most || entry.queue != batch.QueueID || tooLarge {
			break
		}
		batch.Items = append(batch.Items, nodelink.MirroredItem{Sequence: entry.sequence, Content: entry.content})
	}
	batch.Remaining = len(o.entries) - len(batch.Items)
	return batch
}

func (o *outbox) isEmpty() bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return len(o.entries) == 0
}

func (o *outbox) settle(queue string, last int64) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.discard(func(entry *waiting) bool { return entry.queue == queue && entry.sequence <= last })
	o.tidy()
}

func (o *outbox) moveBack(queue string, sequence int64) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	index := slices.IndexFunc(o.entries, func(entry *waiting) bool { return entry.queue == queue && entry.sequence == sequence })
	if index < 0 {
		return
	}
	refused := o.entries[index]
	o.discard(func(entry *waiting) bool { return entry == refused })
	o.append(&waiting{content: refused.content, storedAt: refused.storedAt, size: refused.size})
	o.saveSoon()
}

func (o *outbox) linkedTo(hub string) {
	if hub == "" {
		return
	}
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.hub = hub
	count := o.discard(func(entry *waiting) bool { return entry.hub != "" && entry.hub != hub })
	for _, entry := range o.entries {
		o.disk.stale = o.disk.stale || (entry.saved && entry.hub == "")
		entry.hub = hub
	}
	if count > 0 {
		o.logger.Warn("deleted the notifications that waited for another hub", "count", count)
		o.disk.stale = true
	}
	o.tidy()
}

func (o *outbox) expire() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.dropOld()
	o.forgetPaces()
	o.tidy()
	o.save(saveAfter)
}

func (o *outbox) append(entry *waiting) {
	o.sequence++
	entry.hub, entry.queue, entry.sequence = o.hub, o.queue, o.sequence
	o.hold(entry)
}

func (o *outbox) hold(entry *waiting) {
	o.entries = append(o.entries, entry)
	o.bytes += entry.size
	o.bytesOf[entry.content.AppID] += entry.size
}

func (o *outbox) discard(unwanted func(entry *waiting) bool) int {
	before := len(o.entries)
	o.entries = slices.DeleteFunc(o.entries, func(entry *waiting) bool {
		if !unwanted(entry) {
			return false
		}
		o.release(entry)
		return true
	})
	return before - len(o.entries)
}

func (o *outbox) release(entry *waiting) {
	app := entry.content.AppID
	o.bytes -= entry.size
	if o.bytesOf[app] -= entry.size; o.bytesOf[app] <= 0 {
		delete(o.bytesOf, app)
	}
	if entry.saved {
		o.disk.spent += entry.size
	}
}

func (o *outbox) makeRoom() {
	for o.bytes > mostBytes {
		o.dropFromTheLoudestApp()
	}
}

func (o *outbox) dropFromTheLoudestApp() {
	most := 0
	for _, held := range o.bytesOf {
		most = max(most, held/fairShare)
	}
	o.dropOldest(func(entry *waiting) bool { return o.bytesOf[entry.content.AppID]/fairShare == most })
}

func (o *outbox) dropOldest(matches func(entry *waiting) bool) {
	oldest := slices.IndexFunc(o.entries, matches)
	if oldest < 0 {
		return
	}
	o.release(o.entries[oldest])
	o.entries = slices.Delete(o.entries, oldest, oldest+1)
	o.countLeftOut(1)
}

func (o *outbox) isInALoop(app string) bool {
	if o.paces[app] == nil {
		o.paces[app] = rate.NewLimiter(rate.Every(betweenTurnsOfApp), mostAtOnceOfApp)
	}
	return !o.paces[app].AllowN(o.now(), 1)
}

func (o *outbox) forgetPaces() {
	now := o.now()
	maps.DeleteFunc(o.paces, func(_ string, pace *rate.Limiter) bool { return pace.TokensAt(now) >= mostAtOnceOfApp })
}

func (o *outbox) dropOld() {
	if o.disk.doubtsTheClock() {
		return
	}
	now := o.now()
	o.countLeftOut(o.discard(func(entry *waiting) bool { return now.Sub(entry.storedAt).Abs() >= longestWait }))
}

func (o *outbox) countLeftOut(count int) {
	if count > 0 && o.leftOut == 0 {
		o.logger.Warn("too many notifications wait for the hub, the oldest are left out")
	}
	o.leftOut += int64(count)
}

func (o *outbox) leftOutSoFar() int64 {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.leftOut
}

func signal(news chan struct{}) {
	select {
	case news <- struct{}{}:
	default:
	}
}
