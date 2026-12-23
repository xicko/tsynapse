package files

import (
	"sync"
	"time"
)

const rememberedFor = 7 * 24 * time.Hour

type ledger struct {
	mutex  sync.Mutex
	stored map[string]storedFile
}

type storedFile struct {
	sum string
	at  time.Time
}

func newLedger() *ledger {
	return &ledger{stored: map[string]storedFile{}}
}

func (l *ledger) add(key, sum string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	now := time.Now()
	for known, file := range l.stored {
		if now.Sub(file.at) > rememberedFor {
			delete(l.stored, known)
		}
	}
	l.stored[key] = storedFile{sum: sum, at: now}
}

func (l *ledger) has(key, sum string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	file, found := l.stored[key]
	return found && file.sum == sum
}

func transferKey(senderID, key string) string {
	return senderID + "/" + key
}
