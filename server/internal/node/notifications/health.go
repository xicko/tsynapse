package notifications

import (
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	readerWorks  = "ok"
	readerFailed = "reader-failed"

	newsInterval   = time.Minute
	troubleAfter   = time.Minute
	reportsAtLeast = 12 * time.Hour
)

type health struct {
	now     func() time.Time
	changed chan struct{}

	mutex       sync.Mutex
	hasWorked   bool
	failedSince time.Time
	reported    nodelink.MirrorReport
	reportedAt  time.Time
}

func newHealth(now func() time.Time) *health {
	return &health{now: now, changed: make(chan struct{}, 1)}
}

func (h *health) works() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.hasWorked, h.failedSince = true, time.Time{}
	poke.Send(h.changed)
}

func (h *health) failed() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.failedSince.IsZero() {
		h.failedSince = h.now()
	}
}

func (h *health) state() string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.current()
}

func (h *health) current() string {
	switch {
	case !h.failedSince.IsZero() && h.now().Sub(h.failedSince) >= troubleAfter:
		return readerFailed
	case h.hasWorked && h.failedSince.IsZero():
		return readerWorks
	default:
		return h.reported.State
	}
}

func (h *health) hasNews(leftOut int64) bool {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	state := h.current()
	if state == "" {
		return false
	}
	return state != h.reported.State || leftOut != h.reported.LeftOut || h.now().Sub(h.reportedAt) >= reportsAtLeast
}

func (h *health) reports(report nodelink.MirrorReport) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.reported, h.reportedAt = report, h.now()
}

func (h *health) forgetReport() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.reported, h.reportedAt = nodelink.MirrorReport{}, time.Time{}
}
