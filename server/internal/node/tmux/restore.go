package tmux

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

const (
	plainStyle       = "\x1b[0m"
	drawingLetters   = "\x1b)0"
	usualLetters     = "\x1b)B"
	alternateScreen  = "\x1b[?1049h"
	longestStyle     = 256
	longestPaneTitle = 200
)

var (
	screenFields = []string{
		"version", "pane_pid", "pane_dead", "pane_height", "pane_title", "host", "host_short", "history_size",
		"alternate_on", "alternate_saved_x", "alternate_saved_y", "cursor_x", "cursor_y", "cursor_flag",
		"scroll_region_upper", "scroll_region_lower", "wrap_flag", "insert_flag",
		"keypad_flag", "keypad_cursor_flag",
		"mouse_standard_flag", "mouse_button_flag", "mouse_all_flag", "mouse_sgr_flag",
		"@" + pasting, "@" + focusing,
	}
	switchedOn = []struct{ field, sequence string }{
		{"insert_flag", "\x1b[4h"},
		{"keypad_flag", "\x1b="},
		{"keypad_cursor_flag", "\x1b[?1h"},
		{"mouse_standard_flag", "\x1b[?1000h"},
		{"mouse_button_flag", "\x1b[?1002h"},
		{"mouse_all_flag", "\x1b[?1003h"},
		{"mouse_sgr_flag", "\x1b[?1006h"},
		{"@" + pasting, "\x1b[?" + pasting + "h"},
		{"@" + focusing, "\x1b[?" + focusing + "h"},
	}
	switchedOff = []struct{ field, sequence string }{
		{"wrap_flag", "\x1b[?7l"},
		{"cursor_flag", "\x1b[?25l"},
	}
)

type paneScreen struct {
	state   record
	history [][]byte
	covered [][]byte
	shown   [][]byte
}

func (s paneScreen) redrawn() []byte {
	var drawn bytes.Buffer
	drawn.WriteString(plainStyle + drawingLetters)
	if title := s.title(); title != "" {
		drawn.WriteString("\x1b]2;" + title + "\a")
	}
	if s.state.number("history_size") > 0 {
		writeLines(&drawn, s.history)
		drawn.WriteString("\r\n")
	}
	if s.state.is("alternate_on") {
		writeLines(&drawn, s.covered)
		s.moveTo(&drawn, "alternate_saved_x", "alternate_saved_y")
		drawn.WriteString(alternateScreen + "\x1b[H")
	}
	writeLines(&drawn, s.shown)
	drawn.WriteString(usualLetters)
	if upper, lower := s.state.number("scroll_region_upper"), s.state.number("scroll_region_lower"); upper > 0 || lower+1 < s.state.number("pane_height") {
		fmt.Fprintf(&drawn, "\x1b[%d;%dr", upper+1, lower+1)
	}
	s.moveTo(&drawn, "cursor_x", "cursor_y")
	for _, mode := range switchedOn {
		if s.state.is(mode.field) {
			drawn.WriteString(mode.sequence)
		}
	}
	for _, mode := range switchedOff {
		if s.state[mode.field] == "0" {
			drawn.WriteString(mode.sequence)
		}
	}
	return drawn.Bytes()
}

func (s paneScreen) title() string {
	title := s.state["pane_title"]
	if title == s.state["host"] || title == s.state["host_short"] {
		return ""
	}
	letters := []rune(strings.Map(func(letter rune) rune {
		if unicode.IsControl(letter) {
			return -1
		}
		return letter
	}, title))
	return string(letters[:min(len(letters), longestPaneTitle)])
}

func (s paneScreen) moveTo(drawn *bytes.Buffer, column, row string) {
	fmt.Fprintf(drawn, "\x1b[%d;%dH", s.state.number(row)+1, s.state.number(column)+1)
}

func writeLines(drawn *bytes.Buffer, lines [][]byte) {
	var style []byte
	for place, line := range lines {
		if place > 0 {
			drawn.WriteString("\r\n")
		}
		drawn.Write(style)
		drawn.Write(line)
		style = styleAfter(style, line)
		if len(style) > 0 {
			drawn.WriteString(plainStyle)
		}
	}
}

func styleAfter(style, line []byte) []byte {
	for {
		start := bytes.Index(line, []byte("\x1b["))
		if start < 0 {
			return style
		}
		line = line[start:]
		end := bytes.IndexFunc(line[2:], func(letter rune) bool { return letter >= '@' })
		if end < 0 {
			return style
		}
		sequence := line[:end+3]
		line = line[end+3:]
		parameters, isStyle := bytes.CutSuffix(sequence[2:], []byte("m"))
		switch first, _, _ := bytes.Cut(parameters, []byte(";")); {
		case !isStyle:
		case len(first) == 0 || bytes.Equal(first, []byte("0")):
			style = nil
			if len(parameters) > 1 {
				style = slices.Clone(sequence)
			}
		case len(style)+len(sequence) <= longestStyle:
			style = slices.Concat(style, sequence)
		}
	}
}
