package notifications

import (
	"regexp"
	"strings"
)

const mostWordsAroundSite = 2

var host = regexp.MustCompile(`^[\p{L}\p{N}-]+(\.[\p{L}\p{N}-]+)+(:\d{1,5})?$`)

func splitLeadingSite(body string) (site, rest string) {
	first, rest, separated := strings.Cut(body, "\n\n")
	first = strings.TrimSpace(first)
	if !separated || !host.MatchString(first) {
		return "", body
	}
	return first, rest
}

func siteIn(line string) string {
	words := strings.Fields(line)
	if len(words) > mostWordsAroundSite {
		return ""
	}
	for _, word := range words {
		if host.MatchString(word) {
			return word
		}
	}
	return ""
}
