package secrecy

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	codeLike = regexp.MustCompile(`\p{Nd}(?:[^\p{L}\p{N}]{0,3}\p{Nd}){2,}`)
	labelled = regexp.MustCompile(`(?i)(?:code|kode?|код|código|codice|pin|tan|コード|码|碼|코드)\s*[:=]`)
)

func NamesSecret(text string) bool {
	return secretWords.In(Folded(Visible(text)))
}

func HoldsCode(text string) bool {
	shown := Visible(text)
	folded := Folded(shown)
	return secretWords.In(folded) || codeWords.In(folded) && hasCode(shown)
}

func hasCode(shown string) bool {
	if codeLike.MatchString(shown) || labelled.MatchString(shown) {
		return true
	}
	for word := range strings.FieldsFuncSeq(shown, func(character rune) bool { return !unicode.IsLetter(character) && !unicode.IsNumber(character) }) {
		letters, digits, capitals := 0, 0, 0
		for _, character := range word {
			switch {
			case unicode.IsNumber(character):
				digits++
			case unicode.IsUpper(character):
				capitals++
				letters++
			default:
				letters++
			}
		}
		if letters+digits >= 4 && (digits > 0 && letters > 0 || digits == 0 && capitals == letters) {
			return true
		}
	}
	return false
}
