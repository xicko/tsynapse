package files

import (
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

type ear struct {
	since atomic.Int64
	heard atomic.Int64
}

func (e *ear) listen() {
	e.since.Store(time.Now().UnixNano())
}

func (e *ear) stop() {
	e.since.Store(0)
	e.heard.Add(1)
}

func (e *ear) silence() time.Duration {
	since := e.since.Load()
	if since == 0 {
		return 0
	}
	return clock.Since(time.Unix(0, since))
}
