package terminal

import (
	"sync"
	"time"
)

type usage struct {
	mutex sync.Mutex
	count int
	last  time.Time
}

func (u *usage) open() (closed func()) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.count++
	u.last = time.Now()
	return func() {
		u.mutex.Lock()
		defer u.mutex.Unlock()
		u.count--
	}
}

func (u *usage) mark() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.last = time.Now()
}

func (u *usage) isWithin(limit time.Duration) bool {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.count > 0 && time.Since(u.last) < limit
}

func (u *usage) isOpen() bool {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.count > 0
}
