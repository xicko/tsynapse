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
	longestText = 4 * longestBody
)

var (
	ownNames   = []string{"tsynapse", "tsync", "ntfy"}
	phoneLinks = []string{"kdeconnect", "gsconnect", "yourphone", "phonelink"}

	downloadTitle = regexp.MustCompile(`^\d{1,3}% - `)
)

type posted struct {
	appID    string
	appName  string
	title    string
	body     string
	site     string
	id       string
	replaces bool
	silent   bool
	earlier  bool
	at       time.Time
}

func (p posted) trimmed() posted {
	p.appID = trimmed(p.appID, longestName)
	p.appName = trimmed(p.appName, longestName)
	p.title = trimmed(p.title, longestLine)
	p.body = trimmed(p.body, longestBody)
	p.site = trimmed(p.site, longestLine)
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

func (p posted) isBrowserDownload() bool {
	return p.site == "" && p.isFromBrowser() && downloadTitle.MatchString(p.title)
}

func (p posted) content(platform string) nodelink.MirroredNotification {
	return nodelink.MirroredNotification{
		Platform:     platform,
		AppID:        p.appID,
		AppName:      p.appName,
		Title:        p.title,
		Body:         p.body,
		Conversation: p.site,
		PostedAt:     p.at.UTC(),
		Silent:       p.silent,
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

func trimmed(text string, limit int) string {
	return shortened(strings.TrimSpace(text), limit)
}

func shortened(text string, limit int) string {
	count, end := 0, 0
	for index := range text {
		count++
		if count == limit {
			end = index
		}
		if count > limit {
			return text[:end] + "…"
		}
	}
	return strings.Clone(text)
}
