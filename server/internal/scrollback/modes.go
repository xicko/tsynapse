package scrollback

import (
	"bytes"
	"strconv"
	"strings"
)

type mode int

const (
	screen mode = iota
	cursorKeys
	keypad
	wrapping
	backwardWrapping
	cursor
	mouse
	mouseReport
	focusReport
	bracketedPaste
	modeCount
)

const (
	escape     = 0x1b
	cancel     = 0x18
	substitute = 0x1a
	remove     = 0x7f

	longestSequence = 128
)

var privateModes = map[int]mode{
	1:    cursorKeys,
	7:    wrapping,
	9:    mouse,
	25:   cursor,
	45:   backwardWrapping,
	47:   screen,
	66:   keypad,
	1000: mouse,
	1002: mouse,
	1003: mouse,
	1004: focusReport,
	1006: mouseReport,
	1016: mouseReport,
	1047: screen,
	1049: screen,
	2004: bracketedPaste,
}

var softReset = []mode{cursorKeys, keypad, wrapping, backwardWrapping, cursor, focusReport, bracketedPaste}

type modes struct {
	changed  [modeCount]string
	sequence []byte
}

func (m *modes) clone() modes {
	return modes{changed: m.changed, sequence: bytes.Clone(m.sequence)}
}

func (m *modes) String() string {
	return strings.Join(m.changed[:], "")
}

func (m *modes) follow(output []byte) {
	for len(output) > 0 {
		if len(m.sequence) == 0 {
			start := bytes.IndexByte(output, escape)
			if start < 0 {
				return
			}
			output = output[start:]
		}
		m.take(output[0])
		output = output[1:]
	}
}

func (m *modes) finish(output []byte) (used int) {
	for used < len(output) && len(m.sequence) > 0 && output[used] != escape {
		m.take(output[used])
		used++
	}
	return used
}

func (m *modes) take(next byte) {
	switch {
	case next == escape:
		m.sequence = append(m.sequence[:0], next)
	case next == cancel || next == substitute || len(m.sequence) == longestSequence:
		m.sequence = m.sequence[:0]
	case next < ' ' || next == remove:
	case len(m.sequence) == 1 && next == '[' || len(m.sequence) > 1 && next < '@':
		m.sequence = append(m.sequence, next)
	default:
		m.apply(m.sequence[1:], next)
		m.sequence = m.sequence[:0]
	}
}

func (m *modes) apply(sequence []byte, final byte) {
	if len(sequence) == 0 {
		m.applyEscape(final)
		return
	}
	parameters := string(sequence[1:])
	numbers, private := strings.CutPrefix(parameters, "?")
	switch {
	case parameters == "!" && final == 'p':
		for _, changed := range softReset {
			m.changed[changed] = ""
		}
	case private && (final == 'h' || final == 'l'):
		for number := range strings.SplitSeq(numbers, ";") {
			m.set(number, final)
		}
	}
}

func (m *modes) applyEscape(final byte) {
	switch final {
	case 'c':
		m.changed = [modeCount]string{}
	case '=':
		m.changed[keypad] = "\x1b="
	case '>':
		m.changed[keypad] = ""
	}
}

func (m *modes) set(number string, final byte) {
	parsed, err := strconv.Atoi(number)
	changed, known := privateModes[parsed]
	if err != nil || !known {
		return
	}
	usual := byte('l')
	if changed == wrapping || changed == cursor {
		usual = 'h'
	}
	if final == usual {
		m.changed[changed] = ""
		return
	}
	m.changed[changed] = "\x1b[?" + strconv.Itoa(parsed) + string(final)
}
