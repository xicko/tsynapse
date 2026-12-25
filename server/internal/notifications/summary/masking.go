package summary

import (
	"regexp"
	"strings"
	"unicode"

	"mvdan.cc/xurls/v2"
)

const (
	hiddenNumber = "[number]"
	hiddenLink   = "[link]"
)

var (
	links       = xurls.Relaxed()
	anyScheme   = regexp.MustCompile(`\p{L}[\p{L}\p{N}.+\-]*://\S*`)
	timeOfDay   = regexp.MustCompile(`^(?:[01]?\p{Nd}|2[0-3]):[0-5]\p{Nd}$`)
	longNumbers = regexp.MustCompile(`(?:[01]?\p{Nd}|2[0-3]):[0-5]\p{Nd}\b|[+(]{0,2}\p{Nd}(?:[^\p{L}\p{N}]{0,3}\p{Nd}){3,}`)
	mixedWords  = regexp.MustCompile(`[\p{L}\p{N}]{4,}`)
	plainMix    = regexp.MustCompile(`^(?:\p{L}+\p{Nd}{1,2}|\p{Nd}{1,2}\p{L}+|\p{L}+)$`)
	placeholder = strings.NewReplacer(hiddenNumber, "", hiddenLink, "")
)

func masked(shown string) string {
	shown = links.ReplaceAllString(shown, hiddenLink)
	shown = anyScheme.ReplaceAllString(shown, hiddenLink)
	shown = longNumbers.ReplaceAllStringFunc(shown, func(number string) string {
		if timeOfDay.MatchString(number) {
			return number
		}
		return hiddenNumber
	})
	return mixedWords.ReplaceAllStringFunc(shown, func(word string) string {
		if plainMix.MatchString(word) {
			return word
		}
		return hiddenNumber
	})
}

func isEmpty(shown string) bool {
	return !strings.ContainsFunc(placeholder.Replace(shown), func(character rune) bool {
		return unicode.IsLetter(character) || unicode.IsNumber(character)
	})
}
