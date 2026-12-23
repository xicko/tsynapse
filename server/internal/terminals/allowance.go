package terminals

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/danielgtaylor/huma/v2"
)

const (
	windowParameter = "window"
	smallestWindow  = outputSize
	largestWindow   = 1 << 20
)

type allowance struct {
	window int

	mutex       sync.Mutex
	outstanding int
}

func windowOf(request *http.Request) (int, error) {
	if !request.URL.Query().Has(windowParameter) {
		return 0, nil
	}
	window, err := strconv.Atoi(request.URL.Query().Get(windowParameter))
	if err != nil || window < smallestWindow || window > largestWindow {
		return 0, huma.Error400BadRequest("the window must be a number of bytes from 32768 to 1048576")
	}
	return window, nil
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
