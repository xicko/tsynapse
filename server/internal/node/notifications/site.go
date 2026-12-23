package notifications

import (
	"regexp"
	"slices"
	"strings"
)

const mostWordsAroundSite = 2

var (
	browsers = []string{
		"brave", "browser", "chrome", "chromium", "edge", "firefox",
		"librewolf", "microsoftedge", "msedge", "opera", "vivaldi",
	}

	sites = []*regexp.Regexp{
		regexp.MustCompile(`^([\p{L}\p{N}-]+\.)+\p{L}[\p{L}\p{N}-]*(:\d{1,5})?$`),
		regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}(:\d{1,5})?$`),
		regexp.MustCompile(`^\p{L}[\p{L}\p{N}-]*:\d{1,5}$`),
	}
)

func (p posted) isFromBrowser() bool {
	return slices.ContainsFunc(wordsOf(p.appID+" "+p.appName), func(word string) bool {
		return slices.Contains(browsers, word)
	})
}

func (p posted) withLeadingSite() posted {
	first, rest, separated := strings.Cut(p.body, "\n\n")
	first = strings.TrimSpace(first)
	if separated && p.site == "" && p.isFromBrowser() && isSite(first) {
		p.site, p.body = first, rest
	}
	return p
}

func (p posted) withTexts(texts []string) posted {
	if len(texts) == 0 {
		return p
	}
	if last := len(texts) - 1; last >= 2 && p.isFromBrowser() {
		p.site = siteIn(texts[last])
		if p.site == strings.TrimSpace(texts[last]) {
			texts = texts[:last]
		}
	}
	p.title, p.body = texts[0], strings.Join(texts[1:], "\n")
	return p
}

func siteIn(line string) string {
	words := strings.Fields(line)
	if index := slices.IndexFunc(words, isSite); index >= 0 && len(words) <= mostWordsAroundSite {
		return words[index]
	}
	return ""
}

func isSite(word string) bool {
	return slices.ContainsFunc(sites, func(pattern *regexp.Regexp) bool { return pattern.MatchString(word) })
}
