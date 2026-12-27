package notifications

import (
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	echoWindow  = 24 * time.Hour
	mostEchoes  = 500
	shortestCut = 40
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
	var said []echo
	now := e.now()
	for _, spoken := range wording.Languages {
		sent := echo{title: onlyWords(message.Title.In(spoken)), body: onlyWords(message.Body.In(spoken)), sentAt: now}
		if sent.title != "" && sent.body != "" && !slices.Contains(said, sent) {
			said = append(said, sent)
		}
	}
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.dropOld()
	e.sent = append(e.sent, said...)
	if len(e.sent) > mostEchoes {
		e.sent = slices.Delete(e.sent, 0, len(e.sent)-mostEchoes)
	}
}

func (e *echoes) contains(content NotificationContent) bool {
	if e.ntfyHost != "" && strings.EqualFold(content.Conversation, e.ntfyHost) {
		return true
	}
	text := onlyWords(content.Title + " " + content.Conversation + " " + content.Body)
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.dropOld()
	return slices.ContainsFunc(e.sent, func(sent echo) bool { return sent.fills(text) })
}

func (e *echoes) dropOld() {
	oldest := e.now().Add(-echoWindow)
	e.sent = slices.DeleteFunc(e.sent, func(sent echo) bool { return sent.sentAt.Before(oldest) })
}

func (e echo) fills(text string) bool {
	start := strings.Index(text, e.title)
	if start < 0 {
		return false
	}
	repeated := len(e.title) + e.repeatedBody(text[start+len(e.title)-1:])
	return repeated > len(e.title) && repeated >= len(text)/2
}

func (e echo) repeatedBody(text string) int {
	if strings.Contains(text, e.body) {
		return len(e.body)
	}
	text = strings.TrimSuffix(text, " ")
	for start := range text {
		if len(text)-start < shortestCut {
			break
		}
		if text[start] == ' ' && strings.HasPrefix(e.body, text[start:]) {
			return len(text) - start
		}
	}
	return 0
}

func onlyWords(text string) string {
	words := strings.FieldsFunc(folded(text), func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
	if len(words) == 0 {
		return ""
	}
	return " " + strings.Join(words, " ") + " "
}
