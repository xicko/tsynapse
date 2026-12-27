package summary

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const moneyCategory = "FINANCE"

type Reason string

const (
	Allowed   Reason = ""
	Money     Reason = "money"
	Unchecked Reason = "unchecked"
	Unlisted  Reason = "unlisted"
)

type App struct {
	Platform  string
	ID        string
	Name      string
	Category  *string
	Publisher *string
}

type Text struct {
	App          App
	Title        string
	Conversation string
	Body         string
	PostedAt     time.Time
}

var (
	shortNumber = regexp.MustCompile(`^\+?\p{Nd}{3,6}$`)
	hasDigit    = regexp.MustCompile(`\p{N}`)
)

func (a App) LeftOutFor() Reason {
	switch {
	case known(a.Category) == moneyCategory, namesMoney(a.ID, a.Name, known(a.Publisher)):
		return Money
	case a.Platform != "android":
		return Allowed
	case a.Publisher == nil:
		return Unchecked
	case known(a.Category) == "":
		return Unlisted
	default:
		return Allowed
	}
}

func (t Text) IsPrivate() bool {
	title := secrecy.Visible(t.Title)
	whole := secrecy.Visible(strings.Join([]string{t.Title, t.Conversation, t.Body}, "\n"))
	return secrecy.HoldsCode(whole) || secrecy.NamesSecret(t.App.Name) ||
		shortNumber.MatchString(title) || namesMoney(t.Title, t.Conversation) ||
		moneyWords.In(secrecy.Folded(whole)) && hasDigit.MatchString(whole)
}

func known(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func namesMoney(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return moneyNames.In(secrecy.Folded(name)) })
}
