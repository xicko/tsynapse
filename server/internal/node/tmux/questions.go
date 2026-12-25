package tmux

import (
	"bytes"
	"slices"
	"strings"
)

const (
	escape          = 0x1b
	bell            = 0x07
	longestQuestion = 64

	pasting  = "2004"
	focusing = "1004"
)

var (
	deviceQuestions  = []string{"c", "0c", ">c", ">0c", ">q", ">0q", "5n", "6n", "18t"}
	reportedSince36  = []string{"?996n", "?12$p", "?1004$p", "?1006$p", "?2004$p"}
	coloursAsked     = []string{"10;?", "11;?"}
	cursorStyleAsked = "$q q"
)

type questions struct {
	answeredBy version
	changed    func(mode string, isOn bool)
	pending    []byte
}

func (q *questions) without(output []byte) []byte {
	if len(q.pending) == 0 && bytes.IndexByte(output, escape) < 0 {
		return output
	}
	kept := make([]byte, 0, len(q.pending)+len(output))
	for _, next := range output {
		if len(q.pending) == 0 && next != escape {
			kept = append(kept, next)
			continue
		}
		if next == escape && !q.mayEndWithEscape() {
			kept = append(kept, q.rest()...)
		}
		q.pending = append(q.pending, next)
		if q.isOpen() {
			continue
		}
		sequence := q.rest()
		if !q.isAnswered(string(sequence)) {
			kept = append(kept, sequence...)
		}
	}
	return kept
}

func (q *questions) rest() []byte {
	waiting := q.pending
	q.pending = nil
	return waiting
}

func (q *questions) mayEndWithEscape() bool {
	return len(q.pending) > 2 && (q.pending[1] == ']' || q.pending[1] == 'P')
}

func (q *questions) isOpen() bool {
	sequence := q.pending
	last := sequence[len(sequence)-1]
	if len(sequence) > longestQuestion {
		return false
	}
	if len(sequence) == 1 {
		return true
	}
	switch sequence[1] {
	case '[':
		return len(sequence) == 2 || last >= ' ' && last < '@'
	case ']':
		return isStartOf(sequence[2:], coloursAsked...)
	case 'P':
		return isStartOf(sequence[2:], cursorStyleAsked)
	default:
		return false
	}
}

func isStartOf(asked []byte, questions ...string) bool {
	text := string(asked)
	if strings.HasSuffix(text, "\a") || strings.HasSuffix(text, "\x1b\\") {
		return false
	}
	text = strings.TrimSuffix(text, "\x1b")
	return slices.ContainsFunc(questions, func(question string) bool { return strings.HasPrefix(question, text) })
}

func (q *questions) isAnswered(sequence string) bool {
	if len(sequence) < 2 {
		return false
	}
	asked := sequence[2:]
	switch sequence[1] {
	case '[':
		q.follow(asked)
		return slices.Contains(deviceQuestions, asked) ||
			q.answeredBy.isAtLeast(3, 6) && slices.Contains(reportedSince36, asked) ||
			q.answeredBy.isAtLeast(3, 7) && strings.HasPrefix(asked, "?") && strings.HasSuffix(asked, "$p")
	case ']':
		return q.answeredBy.isAtLeast(3, 4) && slices.Contains(coloursAsked, withoutEnd(asked))
	case 'P':
		return q.answeredBy.isAtLeast(3, 6) && withoutEnd(asked) == cursorStyleAsked
	case 'c':
		q.changed(pasting, false)
		q.changed(focusing, false)
	}
	return false
}

func withoutEnd(asked string) string {
	return strings.TrimSuffix(strings.TrimSuffix(asked, string(rune(bell))), "\x1b\\")
}

func (q *questions) follow(asked string) {
	final := asked[len(asked)-1]
	numbers, isPrivate := strings.CutPrefix(asked[:len(asked)-1], "?")
	if !isPrivate || final != 'h' && final != 'l' {
		return
	}
	for number := range strings.SplitSeq(numbers, ";") {
		if number == pasting || number == focusing {
			q.changed(number, final == 'h')
		}
	}
}
