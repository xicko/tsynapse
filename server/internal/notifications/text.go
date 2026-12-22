package notifications

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

var literalPattern = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func storable(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", "")
}

func folded(text string) string {
	return cases.Fold().String(norm.NFC.String(text))
}

func shortened(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	return string(characters[:limit-1]) + "…"
}
