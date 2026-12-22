package push

import (
	"strings"
	"unicode/utf8"
)

const (
	textLimit  = 3200
	titleLimit = 800
	ellipsis   = "…"
)

func shortened(text string, limit int) string {
	text = strings.ToValidUTF8(text, "")
	size, end := 0, 0
	for index, character := range text {
		size += encodedSize(character)
		if size > limit {
			return text[:end] + ellipsis
		}
		if size <= limit-len(ellipsis) {
			end = index + utf8.RuneLen(character)
		}
	}
	return text
}

func encodedLength(text string) int {
	length := 0
	for _, character := range text {
		length += encodedSize(character)
	}
	return length
}

func encodedSize(character rune) int {
	switch {
	case character == '"' || character == '\\' || character == '\n' || character == '\r' || character == '\t':
		return 2
	case character < ' ':
		return 6
	default:
		return utf8.RuneLen(character)
	}
}
