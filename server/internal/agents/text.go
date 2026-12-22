package agents

import (
	"strings"
	"unicode"
)

func storable(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", "")
}

func shortened(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	return string(characters[:limit-1]) + "…"
}

func oneLine(text string, limit int) string {
	printable := strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return ' '
		}
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, storable(text))
	return shortened(strings.Join(strings.Fields(printable), " "), limit)
}

func hostName(name string) string {
	host, _, _ := strings.Cut(name, ".")
	return host
}
