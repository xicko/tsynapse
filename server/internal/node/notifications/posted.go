package notifications

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestName = 255
	longestLine = 1_000
	longestBody = 10_000
)

var (
	ownNames   = []string{"tsynapse", "tsync", "ntfy"}
	phoneLinks = []string{"kdeconnect", "gsconnect", "yourphone", "phonelink"}

	percentage    = regexp.MustCompile(`\d\s?%`)
	progressTitle = regexp.MustCompile(`^\d{1,3}% - `)
)

type posted struct {
	appID    string
	appName  string
	title    string
	body     string
	site     string
	replaces bool
	at       time.Time
}

func (p posted) trimmed() posted {
	p.appID = strings.TrimSpace(p.appID)
	p.appName = strings.TrimSpace(p.appName)
	p.title = strings.TrimSpace(p.title)
	p.body = strings.TrimSpace(p.body)
	p.site = strings.TrimSpace(p.site)
	return p
}

func (p posted) isEmpty() bool {
	return p.appID == "" || (p.title == "" && p.body == "")
}

func (p posted) isOwn() bool {
	for _, name := range []string{p.appID, p.appName, p.site} {
		if slices.ContainsFunc(wordsOf(name), isOwnName) {
			return true
		}
	}
	title := wordsOf(p.title)
	return p.isFromPhoneLink() && len(title) > 0 && isOwnName(title[0])
}

func (p posted) isFromPhoneLink() bool {
	name := strings.Join(wordsOf(p.appID+" "+p.appName), "")
	return slices.ContainsFunc(phoneLinks, func(link string) bool { return strings.Contains(name, link) })
}

func (p posted) isProgress() bool {
	return progressTitle.MatchString(p.title) || (p.replaces && percentage.MatchString(p.title+"\n"+p.body))
}

func (p posted) content(platform string) nodelink.MirroredNotification {
	return nodelink.MirroredNotification{
		Platform:     platform,
		AppID:        shortened(p.appID, longestName),
		AppName:      shortened(p.appName, longestName),
		Title:        shortened(p.title, longestLine),
		Body:         shortened(p.body, longestBody),
		Conversation: shortened(p.site, longestLine),
		PostedAt:     p.at.UTC(),
	}
}

func isOwnName(word string) bool {
	return slices.Contains(ownNames, word)
}

func wordsOf(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
}

func shortened(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	return string(characters[:limit-1]) + "…"
}
