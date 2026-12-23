package notifications

import (
	"html"
	"regexp"
)

var (
	lineBreak = regexp.MustCompile(`(?i)<br\s*/?>|</p>`)
	picture   = regexp.MustCompile(`(?i)<img\b[^<>]*?\balt="([^"]*)"[^<>]*>`)
	markup    = regexp.MustCompile(`(?i)</?(?:a|b|em|font|html|i|img|p|qt|s|span|strong|u)(?:\s[^<>]*)?/?>`)
	entity    = regexp.MustCompile(`(?i)&(?:amp|lt|gt|quot|apos|nbsp|#\d{1,7}|#x[0-9a-f]{1,6});`)
)

func withoutMarkup(text string) string {
	text = trimmed(text, longestText)
	text = lineBreak.ReplaceAllString(text, "\n")
	text = picture.ReplaceAllString(text, "$1")
	text = markup.ReplaceAllString(text, "")
	return entity.ReplaceAllStringFunc(text, html.UnescapeString)
}
