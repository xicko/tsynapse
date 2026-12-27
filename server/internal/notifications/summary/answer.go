package summary

import (
	"regexp"
	"strings"

	"github.com/clipperhouse/uax29/v2/sentences"

	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostSentences = 3
	longestAnswer = 400
)

var (
	markdownLink = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	lineMarks    = regexp.MustCompile(`(?m)^\s*(?:#{1,6}|[-*•>]|\d{1,2}[.)])\s+`)
	marks        = strings.NewReplacer("*", "", "`", "", "__", "", "~~", "", "<", "", ">", "")
)

func Clean(answer string) string {
	answer = lineMarks.ReplaceAllString(markdownLink.ReplaceAllString(answer, "$1"), "")
	shown := masked(secrecy.Visible(marks.Replace(answer)))
	if isEmpty(shown) {
		return ""
	}
	kept := ""
	found := sentences.FromString(shown)
	for count := 0; count < mostSentences && found.Next(); count++ {
		next := kept + found.Value()
		if len([]rune(strings.TrimSpace(next))) > longestAnswer {
			if kept == "" {
				kept = shorten.To(next, longestAnswer)
			}
			break
		}
		kept = next
	}
	return strings.TrimSpace(kept)
}
