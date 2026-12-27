package agent

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	kindCreate = "create"
	kindChange = "change"
	kindDelete = "delete"
	kindMove   = "move"

	diffLineLimit = 1000
	diffLimit     = 16 << 10
	diffsLimit    = 48 << 10
	mostChanges   = 200
	contextLines  = 3
	pathLimit     = 1000

	unknownPlace = "@@ @@"
)

type hunk struct {
	OldStart int64    `json:"oldStart"`
	OldLines int64    `json:"oldLines"`
	NewStart int64    `json:"newStart"`
	NewLines int64    `json:"newLines"`
	Lines    []string `json:"lines"`
}

func (h hunk) diff() []string {
	lines := make([]string, 0, len(h.Lines)+1)
	lines = append(lines, fmt.Sprintf("@@ -%d,%d +%d,%d @@", h.OldStart, h.OldLines, h.NewStart, h.NewLines))
	return append(lines, h.Lines...)
}

type changeList struct {
	items []nodelink.AgentChange
	bytes int
}

func (c *changeList) add(change nodelink.AgentChange, lines []string) {
	if len(c.items) >= mostChanges {
		return
	}
	change.Added, change.Removed = counted(lines)
	change.Diff, change.Omitted = boundedDiff(lines, min(diffLimit, diffsLimit-c.bytes))
	change.Path, change.From = shorten.Bytes(change.Path, pathLimit), shorten.Bytes(change.From, pathLimit)
	c.bytes += len(change.Diff)
	c.items = append(c.items, change)
}

func counted(lines []string) (added, removed int64) {
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "+"):
			added++
		case strings.HasPrefix(line, "-"):
			removed++
		}
	}
	return added, removed
}

func boundedDiff(lines []string, limit int) (string, int64) {
	var shown strings.Builder
	for index, line := range lines {
		kept := shorten.Bytes(line, diffLineLimit)
		if missing := utf8.RuneCountInString(line[len(kept):]); missing > 0 {
			kept = fmt.Sprintf("%s … %d more characters", kept, missing)
		}
		if shown.Len()+len(kept)+1 > limit {
			return strings.TrimSuffix(shown.String(), "\n"), int64(len(lines) - index)
		}
		shown.WriteString(kept)
		shown.WriteByte('\n')
	}
	return strings.TrimSuffix(shown.String(), "\n"), 0
}

func contentLines(content string) []string {
	if content == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(content, "\n"), "\n")
}

func marked(mark string, lines []string) []string {
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		result = append(result, mark+line)
	}
	return result
}

func createdDiff(content string) []string {
	lines := contentLines(content)
	if len(lines) == 0 {
		return nil
	}
	return append([]string{fmt.Sprintf("@@ -0,0 +1,%d @@", len(lines))}, marked("+", lines)...)
}

func deletedDiff(content string) []string {
	lines := contentLines(content)
	if len(lines) == 0 {
		return nil
	}
	return append([]string{fmt.Sprintf("@@ -1,%d +0,0 @@", len(lines))}, marked("-", lines)...)
}

func replacedDiff(before, after string) []string {
	older, newer := contentLines(before), contentLines(after)
	start := 0
	for start < min(len(older), len(newer)) && older[start] == newer[start] {
		start++
	}
	end := 0
	for end < min(len(older), len(newer))-start && older[len(older)-1-end] == newer[len(newer)-1-end] {
		end++
	}
	return slices.Concat(
		[]string{unknownPlace},
		marked(" ", older[max(0, start-contextLines):start]),
		marked("-", older[start:len(older)-end]),
		marked("+", newer[start:len(newer)-end]),
		marked(" ", older[len(older)-end:min(len(older), len(older)-end+contextLines)]),
	)
}

func isUnified(lines []string) bool {
	return len(lines) > 0 && strings.HasPrefix(lines[0], "@@ ") && !slices.ContainsFunc(lines, func(line string) bool {
		return line != "" && !strings.ContainsRune(` +-\@`, rune(line[0]))
	})
}
