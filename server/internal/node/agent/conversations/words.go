package conversations

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostWords     = 10
	aroundHit     = 400
	beforeHit     = 100
	longestTitle  = 200
	longestInLine = `"\`
)

type words struct {
	all     []string
	sought  [][]byte
	isASCII bool
	lowered []byte
}

func wordsOf(query string) (words, error) {
	length := utf8.RuneCountInString(strings.TrimSpace(query))
	if length < nodelink.ShortestConversationSearch || length > nodelink.LongestConversationSearch || !utf8.ValidString(query) || strings.ContainsRune(query, 0) {
		return words{}, nodelink.Errorf(nodelink.CodeInvalid, "a search needs %d to %d characters", nodelink.ShortestConversationSearch, nodelink.LongestConversationSearch)
	}
	wanted := words{all: strings.Fields(folded(query)), isASCII: true}
	wanted.all = wanted.all[:min(len(wanted.all), mostWords)]
	for _, word := range wanted.all {
		wanted.isASCII = wanted.isASCII && !strings.ContainsFunc(word, func(letter rune) bool { return letter > unicode.MaxASCII })
		if plain := longestPlain(word); plain != "" {
			wanted.sought = append(wanted.sought, []byte(plain))
		}
	}
	return wanted, nil
}

func folded(text string) string {
	return strings.ToLower(norm.NFC.String(text))
}

func longestPlain(word string) string {
	longest := ""
	for _, part := range strings.FieldsFunc(word, func(letter rune) bool { return strings.ContainsRune(longestInLine, letter) }) {
		if len(part) > len(longest) {
			longest = part
		}
	}
	return longest
}

func (w *words) mayBeIn(line []byte) bool {
	if w.isASCII {
		w.lowered = append(w.lowered[:0], line...)
		for index, letter := range w.lowered {
			if 'A' <= letter && letter <= 'Z' {
				w.lowered[index] = letter + 'a' - 'A'
			}
		}
	} else {
		w.lowered = bytes.ToLower(line)
	}
	for _, sought := range w.sought {
		if !bytes.Contains(w.lowered, sought) {
			return false
		}
	}
	return true
}

func (w *words) areIn(text string) bool {
	text = folded(text)
	for _, word := range w.all {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

func (w *words) partAround(text string) string {
	lower := strings.ToLower(text)
	at := strings.Index(lower, strings.Join(w.all, " "))
	for index := 0; at < 0 && index < len(w.all); index++ {
		at = strings.Index(lower, w.all[index])
	}
	if at < 0 || len(lower) != len(text) {
		at = 0
	}
	start := max(0, at-beforeHit)
	for start > 0 && !utf8.RuneStart(text[start]) {
		start--
	}
	return shortened(text[start:], aroundHit)
}

func shortened(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}

func titleFrom(prompt string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(prompt), "\n")
	return shortened(strings.TrimSpace(line), longestTitle)
}
