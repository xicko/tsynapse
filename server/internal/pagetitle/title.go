package pagetitle

import (
	"io"
	"slices"

	"golang.org/x/net/html"
)

func In(page io.Reader) string {
	tokens := html.NewTokenizer(page)
	for isTitle := false; ; {
		kind := tokens.Next()
		if kind == html.ErrorToken || kind == html.TextToken && isTitle {
			return string(tokens.Text())
		}
		name, _ := tokens.TagName()
		if kind == html.StartTagToken && slices.Contains([]string{"body", "svg"}, string(name)) {
			return ""
		}
		isTitle = kind == html.StartTagToken && string(name) == "title"
	}
}
