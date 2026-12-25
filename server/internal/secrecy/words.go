package secrecy

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

type Words []string

func NewWords(list ...string) Words {
	made := make(Words, 0, len(list))
	for _, entry := range list {
		folded := Folded(entry)
		if !strings.HasPrefix(entry, " ") {
			folded = strings.TrimPrefix(folded, " ")
		}
		if !strings.HasSuffix(entry, " ") {
			folded = strings.TrimSuffix(folded, " ")
		}
		made = append(made, folded)
	}
	return made
}

func (w Words) In(folded string) bool {
	return slices.ContainsFunc(w, func(entry string) bool { return strings.Contains(folded, entry) })
}

func Folded(text string) string {
	plain := strings.Map(func(character rune) rune {
		switch {
		case unicode.In(character, unicode.Mn, unicode.Cf):
			return -1
		case unicode.IsLetter(character) || unicode.IsNumber(character):
			return character
		default:
			return ' '
		}
	}, norm.NFKD.String(cases.Fold().String(norm.NFKC.String(text))))
	return " " + strings.Join(strings.Fields(plain), " ") + " "
}

func Visible(text string) string {
	shown := strings.Map(func(character rune) rune {
		switch {
		case unicode.IsSpace(character):
			return ' '
		case unicode.In(character, unicode.C, unicode.Me, unicode.Variation_Selector):
			return -1
		default:
			return character
		}
	}, norm.NFKC.String(strings.ToValidUTF8(text, "")))
	return strings.Join(strings.Fields(shown), " ")
}
