package filesearch

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type nearness int

const (
	exact nearness = iota
	begins
	contains
	other
)

type wish struct {
	words []string
	plain []string
	whole string
}

func wishFor(query string) (wish, error) {
	words := strings.Fields(query)
	whole := strings.Join(words, " ")
	plain := plainly(whole)
	if length := utf8.RuneCountInString(whole); length < nodelink.ShortestFileSearch || length > nodelink.LongestFileSearch || !utf8.ValidString(query) || strings.ContainsRune(query, 0) || plain == "" {
		return wish{}, nodelink.Errorf(nodelink.CodeInvalid, "a search needs %d to %d characters", nodelink.ShortestFileSearch, nodelink.LongestFileSearch)
	}
	return wish{words: words, plain: strings.Fields(plain), whole: plain}, nil
}

func plainly(text string) string {
	if isASCII(text) {
		return strings.ToLower(text)
	}
	withoutMarks, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), text)
	if err != nil {
		withoutMarks = text
	}
	return strings.ToLower(withoutMarks)
}

func isASCII(text string) bool {
	return !strings.ContainsFunc(text, func(letter rune) bool { return letter > unicode.MaxASCII })
}

func (w wish) nearnessOf(name string) nearness {
	plain := plainly(name)
	for _, word := range w.plain {
		if !strings.Contains(plain, word) {
			return other
		}
	}
	stem := plain
	if dot := strings.LastIndexByte(plain, '.'); dot > 0 {
		stem = plain[:dot]
	}
	switch {
	case plain == w.whole || stem == w.whole:
		return exact
	case strings.HasPrefix(plain, w.whole):
		return begins
	default:
		return contains
	}
}
