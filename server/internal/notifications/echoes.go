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
	in     []spoken
	sentAt time.Time
}

type spoken struct {
	title string
	body  string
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
	sent := echo{sentAt: e.now()}
	for _, language := range wording.Languages {
		said := spoken{title: onlyWords(message.Title.In(language)), body: onlyWords(message.Body.In(language))}
		if said.title != "" && said.body != "" && !slices.Contains(sent.in, said) {
			sent.in = append(sent.in, said)
		}
	}
	if len(sent.in) == 0 {
		return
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
	text := onlyWords(content.Title + " " + content.Conversation + " " + content.Body)
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.dropOld()
	return slices.ContainsFunc(e.sent, func(sent echo) bool {
		return slices.ContainsFunc(sent.in, func(said spoken) bool { return said.fills(text) })
	})
}

func (e *echoes) dropOld() {
	oldest := e.now().Add(-echoWindow)
	e.sent = slices.DeleteFunc(e.sent, func(sent echo) bool { return sent.sentAt.Before(oldest) })
}

func (s spoken) fills(text string) bool {
	start := strings.Index(text, s.title)
	if start < 0 {
		return false
	}
	repeated := len(s.title) + s.repeatedBody(text[start+len(s.title)-1:])
	return repeated > len(s.title) && repeated >= len(text)/2
}

func (s spoken) repeatedBody(text string) int {
	if strings.Contains(text, s.body) {
		return len(s.body)
	}
	text = strings.TrimSuffix(text, " ")
	for start := range text {
		if len(text)-start < shortestCut {
			break
		}
		if text[start] == ' ' && strings.HasPrefix(s.body, text[start:]) {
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
