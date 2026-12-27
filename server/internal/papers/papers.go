package papers

import (
	"bufio"
	"io"
	"path"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

const (
	MarkdownType = "text/markdown"

	titledWithin = 256 << 10
)

var (
	markdown = []string{".md", ".markdown"}
	Endings  = append([]string{".html", ".htm"}, markdown...)
)

func IsMarkdown(name string) bool {
	return slices.Contains(markdown, strings.ToLower(path.Ext(name)))
}

func Title(content io.Reader, isMarkdown bool) string {
	content = io.LimitReader(content, titledWithin)
	if isMarkdown {
		return firstHeading(content)
	}
	return titleOfPage(content)
}

func firstHeading(document io.Reader) string {
	lines := bufio.NewScanner(document)
	lines.Buffer(nil, titledWithin)
	for isCode := false; lines.Scan(); {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			isCode = !isCode
		}
		marks := len(line) - len(strings.TrimLeft(line, "#"))
		if isCode || marks == 0 || marks > 6 || len(line) > marks && line[marks] != ' ' {
			continue
		}
		if heading := strings.TrimSpace(strings.Trim(line, "#")); heading != "" {
			return heading
		}
	}
	return ""
}

func titleOfPage(page io.Reader) string {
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
