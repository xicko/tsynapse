package notifications

import (
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	echoWindow     = 24 * time.Hour
	mostEchoes     = 500
	comparedLength = 100
)

type echo struct {
	title  string
	body   string
	sentAt time.Time
}

type echoes struct {
	ntfyHost string
	now      func() time.Time

	mutex sync.Mutex
	sent  []echo
}

func newEchoes(ntfyURL string, now func() time.Time) *echoes {
	guard := &echoes{now: now}
	if parsed, err := url.Parse(ntfyURL); err == nil {
		guard.ntfyHost = parsed.Host
	}
	return guard
}

func (e *echoes) remember(message core.Message) {
	body := []rune(squeezed(strings.TrimSuffix(message.Body, "…")))
	sent := echo{
		title:  squeezed(message.Title),
		body:   strings.TrimSpace(string(body[:min(len(body), comparedLength)])),
		sentAt: e.now(),
	}
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.dropOld()
	e.sent = append(e.sent, sent)
	if len(e.sent) > mostEchoes {
		e.sent = slices.Delete(e.sent, 0, len(e.sent)-mostEchoes)
	}
}

func (e *echoes) contains(content NotificationContent) bool {
	if e.ntfyHost != "" && strings.EqualFold(content.Conversation, e.ntfyHost) {
		return true
	}
	text := squeezed(content.Title + " " + content.Conversation + " " + content.Body)
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.dropOld()
	return slices.ContainsFunc(e.sent, func(sent echo) bool {
		return strings.Contains(text, sent.title) && strings.Contains(text, sent.body)
	})
}

func (e *echoes) dropOld() {
	oldest := e.now().Add(-echoWindow)
	e.sent = slices.DeleteFunc(e.sent, func(sent echo) bool { return sent.sentAt.Before(oldest) })
}

func squeezed(text string) string {
	return folded(strings.Join(strings.Fields(text), " "))
}
