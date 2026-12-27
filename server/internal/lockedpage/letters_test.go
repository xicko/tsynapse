package lockedpage

import (
	"strings"
	"testing"
)

func TestTheBrowserIsToldHowAPageIsWritten(t *testing.T) {
	t.Parallel()
	far := strings.Repeat(" ", namedWithin)
	for content, want := range map[string]struct{ written, letters string }{
		"<p>caf\u00e9":                        {"<p>caf\u00e9", "utf-8"},
		"\ufeff<p>caf\u00e9":                  {"<p>caf\u00e9", "utf-8"},
		"\xff\xfe<\x00p\x00>\x00\xe9\x00":     {"<p>\u00e9", "utf-8"},
		"\xfe\xff\x00<\x00p\x00>\x00\xe9":     {"<p>\u00e9", "utf-8"},
		"<p>caf\xe9":                          {"<p>caf\xe9", "windows-1252"},
		"<meta charset=iso-8859-1><p>caf\xe9": {"<meta charset=iso-8859-1><p>caf\xe9", "iso-8859-1"},
		"<META CHARSET='Shift_JIS'>\x93\xfa":  {"<META CHARSET='Shift_JIS'>\x93\xfa", "shift_jis"},
		`<meta http-equiv="Content-Type" content="text/html; charset=GBK">` + "\xc8\xd5": {
			`<meta http-equiv="Content-Type" content="text/html; charset=GBK">` + "\xc8\xd5", "gbk",
		},
		"<meta charset=utf-16>\xe9":         {"<meta charset=utf-16>\xe9", "utf-8"},
		"<meta charset='a; b\r\nc: d'>\xe9": {"<meta charset='a; b\r\nc: d'>\xe9", "windows-1252"},
		"<!-- <meta charset=gbk> -->\xe9":   {"<!-- <meta charset=gbk> -->\xe9", "windows-1252"},
		"<p>caf\u00e9" + far + "\xe9":       {"<p>caf\u00e9" + far + "\xe9", "utf-8"},
		far[1:] + "\u00e9" + "\xe9":         {far[1:] + "\u00e9" + "\xe9", "windows-1252"},
		far + "<meta charset=gbk>" + "\xe9": {far + "<meta charset=gbk>" + "\xe9", "windows-1252"},
	} {
		if written, letters := lettersOf([]byte(content)); string(written) != want.written || letters != want.letters {
			t.Errorf("%q is written as %q in %s, want %q in %s", content, written, letters, want.written, want.letters)
		}
	}
}
