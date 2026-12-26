package httperror

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var writtenSmall = []string{"adb", "apt", "macOS", "pmset", "systemd", "tmux", "tsyn", "tsynapse", "winget"}

func BeginLarge(message string) string {
	word, _, _ := strings.Cut(message, " ")
	word = strings.TrimRight(word, ",.:;?!")
	if slices.Contains(writtenSmall, word) || strings.ContainsFunc(word, isNoPartOfAWord) {
		return message
	}
	first, width := utf8.DecodeRuneInString(message)
	if first == utf8.RuneError {
		return message
	}
	return string(unicode.ToUpper(first)) + message[width:]
}

func isNoPartOfAWord(sign rune) bool {
	return !unicode.IsLetter(sign) && sign != '-'
}
