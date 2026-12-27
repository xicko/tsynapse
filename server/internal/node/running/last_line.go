package running

import (
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const rememberedBytes = 16 << 10

type lastLine struct {
	mutex sync.Mutex
	tail  []byte
}

func (l *lastLine) Write(written []byte) (int, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.tail = append(l.tail, written...)
	if excess := len(l.tail) - rememberedBytes; excess > rememberedBytes {
		l.tail = slices.Clone(l.tail[excess:])
	}
	return len(written), nil
}

func (l *lastLine) shown(longest int) string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	lines := strings.FieldsFunc(ansi.Strip(strings.ToValidUTF8(string(l.tail), "")), func(character rune) bool {
		return character == '\n' || character == '\r'
	})
	for _, line := range slices.Backward(lines) {
		if strings.ContainsFunc(line, func(character rune) bool { return unicode.IsLetter(character) || unicode.IsNumber(character) }) {
			return shorten.Line(line, longest)
		}
	}
	return ""
}
