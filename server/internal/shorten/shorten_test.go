package shorten

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSaysThatSomethingIsMissing(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"":            "",
		"өглөө":       "өглөө",
		"өглөөний":    "өглө…",
		"👍👍👍👍👍":       "👍👍👍👍👍",
		"👍👍👍👍👍👍":      "👍👍👍👍…",
		"a line\n\nb": "a li…",
	} {
		if got := To(text, 5); got != want {
			t.Errorf("To(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestKeepsTheFirstCharacters(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{"": "", "өгл": "өгл", "өглөө": "өгл", "a👍b👍": "a👍b"} {
		if got := First(text, 3); got != want {
			t.Errorf("First(%q) = %q, want %q", text, got, want)
		}
	}
	if got := First("abc", 0); got != "" {
		t.Errorf("First() with no room = %q", got)
	}
}

func TestMakesOneLine(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		" two\n\twords ":       "two words",
		"a\x00b\u202ec\x1b[0m": "abc[0m",
		"one two three four":   "one two t…",
	} {
		if got := Line(text, 10); got != want {
			t.Errorf("Line(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestKeepsWhatCanBePrinted(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{"a\x00b\nc\xffd é": "abcd é", " a name\t": "a name", "өглөөний мэнд": "өглөө"} {
		if got := Printable(text, len([]rune(want))); got != want {
			t.Errorf("Printable(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestCutsBytesBetweenCharacters(t *testing.T) {
	t.Parallel()
	text := strings.Repeat("aө👍", 3)
	for room := range len(text) + 2 {
		got := Bytes(text, room)
		if !utf8.ValidString(got) || !strings.HasPrefix(text, got) || len(got) > room || room-len(got) >= utf8.UTFMax && got != text {
			t.Errorf("Bytes() with room for %d = %q", room, got)
		}
	}
	if got := Bytes("өө", 4); got != "өө" {
		t.Errorf("Bytes() took a character that has room: %q", got)
	}
}

func TestCountsWhatIsMissing(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{"short": "short", "өглөөний": "өгл\n… 5 more characters"} {
		if got := Counted(text, 7); got != want {
			t.Errorf("Counted(%q) = %q, want %q", text, got, want)
		}
	}
}
