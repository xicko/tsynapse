package shorten

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const mark = "…"

func To(text string, characters int) string {
	if len(First(text, characters)) == len(text) {
		return text
	}
	return First(text, characters-1) + mark
}

func First(text string, characters int) string {
	count := 0
	for index := range text {
		if count == characters {
			return text[:index]
		}
		count++
	}
	return text
}

func Line(text string, characters int) string {
	printable := strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return ' '
		}
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, text)
	return To(strings.Join(strings.Fields(printable), " "), characters)
}

func Printable(text string, characters int) string {
	printable := strings.Map(func(character rune) rune {
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, strings.ToValidUTF8(text, ""))
	return First(strings.TrimSpace(printable), characters)
}

func Bytes(text string, bytes int) string {
	if len(text) <= bytes {
		return text
	}
	return strings.ToValidUTF8(text[:bytes], "")
}

func Counted(text string, bytes int) string {
	shown := Bytes(text, bytes)
	if missing := utf8.RuneCountInString(text[len(shown):]); missing > 0 {
		return fmt.Sprintf("%s\n%s %d more characters", shown, mark, missing)
	}
	return shown
}
