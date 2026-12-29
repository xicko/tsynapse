package shorten

import (
	"strings"
	"unicode/utf8"
)

const (
	LeftOut = "[…]"
	fence   = "```"
)

func Ends(text string, whole, first, last int) (short string, isCut bool) {
	characters := utf8.RuneCountInString(text)
	if characters <= max(whole, first+last) {
		return text, false
	}
	head := First(text, first)
	head = head[:endOfLine(head)]
	tail := text[len(First(text, characters-last)):]
	tail = tail[startOfLine(tail):]
	before := strings.TrimSuffix(text, tail)
	head, tail = strings.TrimRight(head, " \n"), strings.TrimRight(tail, " \n")
	if isInCode(head) {
		head += "\n" + fence
	}
	if isInCode(before) {
		tail = fence + "\n" + tail
	}
	return head + "\n\n" + LeftOut + "\n\n" + tail, true
}

func endOfLine(head string) int {
	if line := strings.LastIndexByte(head, '\n'); line > len(head)/2 {
		return line
	}
	if word := strings.LastIndexByte(head, ' '); word > 0 {
		return word
	}
	return len(head)
}

func startOfLine(tail string) int {
	if line := strings.IndexByte(tail, '\n'); line >= 0 && line < len(tail)/2 {
		return line + 1
	}
	return strings.IndexByte(tail, ' ') + 1
}

func isInCode(text string) bool {
	isOpen := false
	for line := range strings.Lines(text) {
		if strings.HasPrefix(strings.TrimSpace(line), fence) {
			isOpen = !isOpen
		}
	}
	return isOpen
}
