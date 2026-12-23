package adb

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxOutputBytes  = 1 << 20
	maxEncodedBytes = 3 << 20
	headBytes       = 64 << 10
	noteBytes       = 64
	tailBytes       = maxOutputBytes - headBytes
	longestLine     = 4 << 10
	escapedBytes    = len(`\u0000`)
)

type cappedOutput struct {
	head  []byte
	tail  []byte
	next  int
	total int
}

func (o *cappedOutput) Write(data []byte) (int, error) {
	o.total += len(data)
	written := len(data)
	first := min(len(data), headBytes-len(o.head))
	o.head = append(o.head, data[:first]...)
	data = data[first:]
	if len(data) > tailBytes {
		data = data[len(data)-tailBytes:]
	}
	grown := min(len(data), tailBytes-len(o.tail))
	o.tail = append(o.tail, data[:grown]...)
	for data = data[grown:]; len(data) > 0; {
		copied := copy(o.tail[o.next:], data)
		o.next = (o.next + copied) % tailBytes
		data = data[copied:]
	}
	return written, nil
}

func (o *cappedOutput) text() (string, bool) {
	tail := string(o.tail[o.next:]) + string(o.tail[:o.next])
	if whole := string(o.head) + tail; len(whole) == o.total {
		if text := readable(whole); fits(text) {
			return text, false
		}
	}
	head := untilLineEnd(readable(string(o.head)))
	tail = fromLineStart(lastPart(readable(tail), maxOutputBytes-noteBytes-len(head), maxEncodedBytes-noteBytes-encodedLength(head)))
	note := fmt.Sprintf("[… %d bytes are left out here …]\n", max(0, o.total-len(head)-len(tail)))
	return head + note + tail, true
}

func readable(text string) string {
	return strings.ToValidUTF8(text, string(utf8.RuneError))
}

func fits(text string) bool {
	return len(text) <= maxOutputBytes && encodedLength(text) <= maxEncodedBytes
}

func untilLineEnd(text string) string {
	if end := strings.LastIndexByte(text, '\n'); end >= 0 && len(text)-end <= longestLine {
		return text[:end+1]
	}
	return text + "\n"
}

func fromLineStart(text string) string {
	if end := strings.IndexByte(text[:min(len(text), longestLine)], '\n'); end >= 0 {
		return text[end+1:]
	}
	return text
}

func lastPart(text string, size, encoded int) string {
	start := len(text)
	for start > 0 {
		character, width := utf8.DecodeLastRuneInString(text[:start])
		size -= width
		encoded -= encodedSize(character)
		if size < 0 || encoded < 0 {
			break
		}
		start -= width
	}
	return text[start:]
}

func encodedLength(text string) int {
	encoded := 0
	for _, character := range text {
		encoded += encodedSize(character)
	}
	return encoded
}

func encodedSize(character rune) int {
	switch character {
	case '"', '\\', '<', '>', '&', '\u2028', '\u2029':
		return escapedBytes
	}
	if character < ' ' {
		return escapedBytes
	}
	return utf8.RuneLen(character)
}
