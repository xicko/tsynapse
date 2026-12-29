package push

import (
	"maps"
	"slices"
	"sync"
	"time"
)

const (
	rememberSentFor = 7 * 24 * time.Hour
	mostWithdrawn   = 60
)

type sentMessage struct {
	id        string
	at        time.Time
	holders   map[target]heldMessage
	needless  map[string]struct{}
	items     []string
	isRequest bool
}

type heldMessage struct {
	message
	sentAt time.Time
}

type withdrawnMessage struct {
	key string
	at  time.Time
}

type ledger struct {
	now       func() time.Time
	startedAt time.Time

	mutex     sync.Mutex
	sent      map[string]*sentMessage
	withdrawn map[string]time.Time
	gone      map[string]time.Time
	taken     map[string][]withdrawnMessage
	cut       map[string]time.Time
}

func newLedger(now func() time.Time) *ledger {
	return &ledger{
		now:       now,
		startedAt: now(),
		sent:      map[string]*sentMessage{},
		withdrawn: map[string]time.Time{},
		gone:      map[string]time.Time{},
		taken:     map[string][]withdrawnMessage{},
		cut:       map[string]time.Time{},
	}
}

func (l *ledger) expect(key, id string, items []string, isRequest bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.forgetOld()
	delete(l.withdrawn, key)
	for deviceID, keys := range l.taken {
		l.taken[deviceID] = slices.DeleteFunc(keys, func(one withdrawnMessage) bool { return one.key == key })
	}
	expected := l.entry(key)
	expected.id, expected.isRequest = id, isRequest
	clear(expected.needless)
	expected.items = slices.DeleteFunc(slices.Clone(items), func(item string) bool {
		_, isGone := l.gone[item]
		return isGone
	})
}

func (l *ledger) itemsOf(keys []string) []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	var items []string
	for _, key := range keys {
		if found, known := l.sent[key]; known {
			items = append(items, found.items...)
			found.items = nil
		}
	}
	for _, item := range items {
		l.gone[item] = l.now()
	}
	return items
}

func (l *ledger) finish(keys []string) (over, unknown []string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	shownBy := map[string]string{}
	for key, one := range l.sent {
		for _, item := range one.items {
			shownBy[item] = key
		}
	}
	for _, key := range keys {
		l.gone[key] = l.now()
		if message, isItem := shownBy[key]; isItem {
			one := l.sent[message]
			one.items = slices.DeleteFunc(one.items, func(item string) bool { return item == key })
			if len(one.items) == 0 {
				over = append(over, message)
			}
			continue
		}
		found, isKnown := l.sent[key]
		if !isKnown {
			unknown = append(unknown, key)
		} else if len(found.items) == 0 {
			over = append(over, key)
		}
	}
	return over, unknown
}

func (l *ledger) through(item string) []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, one := range l.sent {
		if place := slices.Index(one.items, item); place >= 0 {
			return slices.Clone(one.items[:place+1])
		}
	}
	return []string{item}
}

func (l *ledger) asks(key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	found, known := l.sent[key]
	return known && found.isRequest
}

func (l *ledger) read(deviceID, key, id string) (isNewest bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	found, known := l.sent[key]
	if !known {
		return true
	}
	if found.id != id {
		return false
	}
	delete(found.holders, phone(deviceID))
	return true
}

func (l *ledger) begin(to target, outgoing message) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if _, isWithdrawn := l.withdrawn[outgoing.Key]; isWithdrawn {
		return false
	}
	started := l.entry(outgoing.Key)
	if _, isNeedless := started.needless[to.deviceID]; isNeedless {
		return false
	}
	started.holders[to] = heldMessage{message: outgoing, sentAt: l.now()}
	return true
}

func (l *ledger) spare(deviceID, key string) (mayHaveIt bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	found, isKnown := l.sent[key]
	if !isKnown {
		return l.now().Sub(l.startedAt) < rememberSentFor
	}
	found.needless[deviceID] = struct{}{}
	_, mayHaveIt = found.holders[phone(deviceID)]
	delete(found.holders, phone(deviceID))
	return mayHaveIt
}

func (l *ledger) withdraw(keys []string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.forgetOld()
	for _, key := range keys {
		l.withdrawn[key] = l.now()
	}
}

func (l *ledger) isWithdrawn(key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	_, isWithdrawn := l.withdrawn[key]
	return isWithdrawn
}

func (l *ledger) holdersOf(keys []string) (holders map[target][]string, unknown []string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	holders = map[target][]string{}
	for _, key := range keys {
		if _, isWithdrawn := l.withdrawn[key]; !isWithdrawn {
			continue
		}
		found, known := l.sent[key]
		if !known {
			if l.now().Sub(l.startedAt) < rememberSentFor {
				unknown = append(unknown, key)
			}
			continue
		}
		for holder := range found.holders {
			holders[holder] = append(holders[holder], key)
		}
		clear(found.holders)
	}
	return holders, unknown
}

func (l *ledger) take(deviceID string, keys []string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, key := range keys {
		l.taken[deviceID] = append(l.taken[deviceID], withdrawnMessage{key: key, at: l.now()})
	}
	if tooMany := len(l.taken[deviceID]) - mostWithdrawn; tooMany > 0 {
		l.cut[deviceID] = l.taken[deviceID][tooMany-1].at
		l.taken[deviceID] = slices.Delete(l.taken[deviceID], 0, tooMany)
	}
}

func (l *ledger) takenFrom(deviceID string) (newest []string, wholeSince time.Time) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	keys := make([]string, 0, len(l.taken[deviceID]))
	for _, one := range l.taken[deviceID] {
		keys = append(keys, one.key)
	}
	return keys, slices.MaxFunc([]time.Time{l.startedAt, l.cut[deviceID], l.now().Add(-rememberSentFor)}, time.Time.Compare)
}

func (l *ledger) entry(key string) *sentMessage {
	found, known := l.sent[key]
	if !known {
		found = &sentMessage{holders: map[target]heldMessage{}, needless: map[string]struct{}{}}
		l.sent[key] = found
	}
	found.at = l.now()
	return found
}

func (l *ledger) forgetOld() {
	now := l.now()
	maps.DeleteFunc(l.sent, func(_ string, one *sentMessage) bool { return now.Sub(one.at) >= rememberSentFor })
	for _, one := range l.sent {
		one.forgetEnded(now)
	}
	maps.DeleteFunc(l.withdrawn, func(_ string, at time.Time) bool { return now.Sub(at) >= rememberSentFor })
	maps.DeleteFunc(l.gone, func(_ string, at time.Time) bool { return now.Sub(at) >= rememberSentFor })
	for deviceID, keys := range l.taken {
		l.taken[deviceID] = slices.DeleteFunc(keys, func(one withdrawnMessage) bool { return now.Sub(one.at) >= rememberSentFor })
	}
}
