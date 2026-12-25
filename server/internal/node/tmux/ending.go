package tmux

import (
	"bytes"
	"slices"
	"strconv"
	"unicode"
	"unicode/utf8"
)

const (
	tailLength = 8 << 10
	eraseLine  = "\r\x1b[K"
)

var recognizedBy = []int{256, 64, 16}

func (s paneScreen) after(received []byte) []byte {
	lines := s.lines()
	known := lettersOf(received)
	if len(lines) == 0 {
		return nil
	}
	last := lettersOf(lines[len(lines)-1])
	place, column, isKnown := positionAfter(known, lines)
	switch {
	case isKnown && place == len(lines)-1 && column == len(last), !isKnown && bytes.Contains(known, last):
		return nil
	case !isKnown || s.state.is("alternate_on"):
		return append([]byte(startOver), s.redrawn()...)
	}
	var missing bytes.Buffer
	switch letters := lettersOf(lines[place]); {
	case column < len(letters) && column > 0:
		missing.WriteString(eraseLine)
	case column > 0:
		place++
		if ends := lineEndsAfter(received); ends == 0 {
			missing.WriteString("\r\n")
		} else {
			for ; ends > 1 && len(lettersOf(lines[place])) == 0; ends-- {
				place++
			}
		}
	}
	writeLines(&missing, lines[place:])
	if s.state.number("cursor_x") == 0 {
		missing.WriteString("\r\n")
	}
	return missing.Bytes()
}

func (s paneScreen) lines() [][]byte {
	lines := slices.Clone(s.shown)
	if s.state.number("history_size") > 0 {
		lines = slices.Concat(s.history, s.shown)
	}
	for len(lines) > 0 && len(lettersOf(lines[len(lines)-1])) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func positionAfter(known []byte, lines [][]byte) (place, column int, isKnown bool) {
	if len(known) == 0 {
		return 0, 0, true
	}
	var all []byte
	starts := make([]int, len(lines))
	for number, line := range lines {
		starts[number] = len(all)
		all = append(all, lettersOf(line)...)
	}
	for _, length := range recognizedBy {
		end := known[max(0, len(known)-length):]
		found := bytes.LastIndex(all, end)
		if found < 0 {
			continue
		}
		position := found + len(end)
		for place = len(lines) - 1; starts[place] >= position; {
			place--
		}
		return place, position - starts[place], true
	}
	return 0, 0, false
}

func lineEndsAfter(received []byte) int {
	ends := 0
	for len(received) > 0 {
		sequence := received[:1]
		if received[0] == escape {
			sequence = sequenceAt(received)
		}
		switch {
		case received[0] == '\n':
			ends++
		case received[0] >= ' ':
			ends = 0
		}
		received = received[len(sequence):]
	}
	return ends
}

func lettersOf(output []byte) []byte {
	var letters []byte
	for len(output) > 0 {
		if output[0] == escape {
			sequence := sequenceAt(output)
			if columns, goesBack := bytes.CutSuffix(sequence, []byte("D")); goesBack && len(columns) > 1 {
				letters = withoutLast(letters, columnsIn(columns[2:]))
			}
			output = output[len(sequence):]
			continue
		}
		letter, size := utf8.DecodeRune(output)
		switch {
		case letter == '\b':
			letters = withoutLast(letters, 1)
		case unicode.IsPrint(letter):
			letters = append(letters, output[:size]...)
		}
		output = output[size:]
	}
	return bytes.ReplaceAll(letters, []byte(" "), nil)
}

func columnsIn(parameter []byte) int {
	columns, err := strconv.Atoi(string(parameter))
	if err != nil {
		return 1
	}
	return columns
}

func withoutLast(letters []byte, count int) []byte {
	for range min(count, len(letters)) {
		_, size := utf8.DecodeLastRune(letters)
		letters = letters[:len(letters)-size]
	}
	return letters
}

func sequenceAt(output []byte) []byte {
	if len(output) < 2 {
		return output
	}
	switch output[1] {
	case '[':
		if end := bytes.IndexFunc(output[2:], func(letter rune) bool { return letter >= '@' && letter <= '~' }); end >= 0 {
			return output[:end+3]
		}
	case ']', 'P', '_', '^':
		for place := 2; place < len(output); place++ {
			if output[place] == bell {
				return output[:place+1]
			}
			if output[place] == escape && place+1 < len(output) {
				return output[:place+2]
			}
		}
	case '(', ')':
		return output[:min(3, len(output))]
	default:
		return output[:2]
	}
	return output
}
