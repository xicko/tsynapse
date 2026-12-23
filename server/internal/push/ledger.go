package push

import (
	"maps"
	"slices"
	"sync"
	"time"
)

const (
	rememberSentFor      = 7 * 24 * time.Hour
	rememberWithdrawnFor = 24 * time.Hour
	mostWithdrawn        = 60
)

type sentMessage struct {
	id      string
	at      time.Time
	devices map[string]struct{}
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
	taken     map[string][]withdrawnMessage
}

func newLedger(now func() time.Time) *ledger {
	return &ledger{
		now:       now,
		startedAt: now(),
		sent:      map[string]*sentMessage{},
		withdrawn: map[string]time.Time{},
		taken:     map[string][]withdrawnMessage{},
	}
}

func (l *ledger) expect(key, id string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.forgetOld()
	delete(l.withdrawn, key)
	for deviceID, keys := range l.taken {
		l.taken[deviceID] = slices.DeleteFunc(keys, func(one withdrawnMessage) bool { return one.key == key })
	}
	l.entry(key).id = id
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
	delete(found.devices, deviceID)
	return true
}

func (l *ledger) begin(deviceID, key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if _, isWithdrawn := l.withdrawn[key]; isWithdrawn {
		return false
	}
	l.entry(key).devices[deviceID] = struct{}{}
	return true
}

func (l *ledger) withdraw(keys []string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.forgetOld()
	for _, key := range keys {
		l.withdrawn[key] = l.now()
	}
}

func (l *ledger) holdersOf(keys []string) (holders map[string][]string, unknown []string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	holders = map[string][]string{}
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
		for deviceID := range found.devices {
			holders[deviceID] = append(holders[deviceID], key)
		}
		clear(found.devices)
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
		l.taken[deviceID] = slices.Delete(l.taken[deviceID], 0, tooMany)
	}
}

func (l *ledger) takenFrom(deviceID string) []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	keys := make([]string, 0, len(l.taken[deviceID]))
	for _, one := range l.taken[deviceID] {
		keys = append(keys, one.key)
	}
	return keys
}

func (l *ledger) entry(key string) *sentMessage {
	found, known := l.sent[key]
	if !known {
		found = &sentMessage{devices: map[string]struct{}{}}
		l.sent[key] = found
	}
	found.at = l.now()
	return found
}

func (l *ledger) forgetOld() {
	now := l.now()
	maps.DeleteFunc(l.sent, func(_ string, one *sentMessage) bool { return now.Sub(one.at) >= rememberSentFor })
	maps.DeleteFunc(l.withdrawn, func(_ string, at time.Time) bool { return now.Sub(at) >= rememberWithdrawnFor })
	for deviceID, keys := range l.taken {
		l.taken[deviceID] = slices.DeleteFunc(keys, func(one withdrawnMessage) bool { return now.Sub(one.at) >= rememberWithdrawnFor })
	}
}
