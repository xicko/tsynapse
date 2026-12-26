package summary

import (
	"strings"

	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const longestReading = 1000

type Reading struct {
	App  string
	From string
	Chat string
	Text string
}

func (t Text) HoldsSecret() bool {
	if t.IsPrivate() || secrecy.Guess(t.Body) != secrecy.Nothing {
		return true
	}
	for line := range strings.Lines(t.Body) {
		if secrecy.Guess(line) != secrecy.Nothing {
			return true
		}
	}
	return false
}

func (t Text) Reading() (reading Reading, isUseful bool) {
	shown, isUseful := t.shown(longestReading)
	return Reading{App: shown.App, From: shown.From, Chat: shown.Chat, Text: shown.Text}, isUseful
}

func (r Reading) Has(words string) bool {
	shown := strings.Join([]string{r.From, r.Chat, r.Text}, "\n")
	wanted := strings.TrimSpace(secrecy.Folded(words))
	if wanted == "" {
		return strings.Contains(shown, strings.TrimSpace(words))
	}
	return strings.Contains(secrecy.Folded(shown), wanted)
}
