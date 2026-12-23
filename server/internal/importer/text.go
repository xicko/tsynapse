package importer

import (
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

func clean(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", ""))
}

func cut(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	return string(characters[:limit-1]) + "…"
}

func firstText(limit int, texts ...string) string {
	for _, text := range texts {
		if text = clean(text); text != "" {
			return cut(text, limit)
		}
	}
	return ""
}

func unmangled(name string) string {
	bytes, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(name))
	if err != nil || !utf8.Valid(bytes) {
		return name
	}
	return string(bytes)
}

func notAfter(moment *time.Time, now time.Time) time.Time {
	if moment == nil || moment.After(now) {
		return now
	}
	return *moment
}
