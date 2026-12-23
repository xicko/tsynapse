package terminals

import "sync"

type allowance struct {
	window int

	mutex       sync.Mutex
	outstanding int
}

func (a *allowance) limited() bool {
	return a.window > 0
}

func (a *allowance) left(wanted int) int {
	if !a.limited() {
		return wanted
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return min(wanted, a.window-a.outstanding)
}

func (a *allowance) spend(count int) {
	if !a.limited() {
		return
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.outstanding += count
}

func (a *allowance) restore(count int) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if count < 1 || count > a.outstanding {
		return false
	}
	a.outstanding -= count
	return true
}
