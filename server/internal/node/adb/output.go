package adb

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

const (
	maxOutputBytes  = 1 << 20
	maxEncodedBytes = 3 << 20
	escapedBytes    = len(`\u0000`)
)

type cappedOutput struct {
	buffer    bytes.Buffer
	truncated bool
}

func (o *cappedOutput) Write(data []byte) (int, error) {
	kept := data[:min(len(data), maxOutputBytes-o.buffer.Len())]
	o.truncated = o.truncated || len(kept) < len(data)
	o.buffer.Write(kept)
	return len(data), nil
}

func (o *cappedOutput) text() (string, bool) {
	text := strings.ToValidUTF8(o.buffer.String(), string(utf8.RuneError))
	end := linkPrefix(text)
	return text[:end], o.truncated || end < len(text)
}

func linkPrefix(text string) int {
	encoded := 0
	for index, character := range text {
		encoded += encodedSize(character)
		if index+utf8.RuneLen(character) > maxOutputBytes || encoded > maxEncodedBytes {
			return index
		}
	}
	return len(text)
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
