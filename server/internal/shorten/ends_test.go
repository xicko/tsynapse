package shorten

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestKeepsBothEndsOfALongText(t *testing.T) {
	t.Parallel()
	many := strings.Repeat("a line of work\n", 40)
	for name, test := range map[string]struct{ text, want string }{
		"a short text":     {"Done.\n\nNothing is open.", "Done.\n\nNothing is open."},
		"whole lines":      {"The result stands here.\nAnd then\n" + many + "It ends so.\nNothing is open.", "The result stands here.\nAnd then\n\n[…]\n\na line of work\nIt ends so.\nNothing is open."},
		"whole words":      {strings.Repeat("өглөө ", 60), strings.TrimSpace(strings.Repeat("өглөө ", 6)) + "\n\n[…]\n\n" + strings.TrimSpace(strings.Repeat("өглөө ", 8))},
		"a text in code":   {"It ran this long command:\n```\n" + many + "ok\n```\nNothing is open.", "It ran this long command:\n```\n```\n\n[…]\n\n```\na line of work\nok\n```\nNothing is open."},
		"one endless word": {strings.Repeat("界", 300), strings.Repeat("界", 40) + "\n\n[…]\n\n" + strings.Repeat("界", 50)},
	} {
		got, isCut := Ends(test.text, 100, 40, 50)
		if got != test.want || isCut != (got != test.text) || !utf8.ValidString(got) {
			t.Errorf("%s became %q (cut: %t), want %q", name, got, isCut, test.want)
		}
	}
}
