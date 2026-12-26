package lockedpage

import (
	"strings"
	"testing"
)

func TestAPageArrivesInUTF8(t *testing.T) {
	t.Parallel()
	for content, want := range map[string]string{
		"<p>caf\u00e9":                        "<p>caf\u00e9",
		"<meta charset=iso-8859-1><p>caf\xe9": "<meta charset=iso-8859-1><p>caf\u00e9",
		"<p>caf\xe9":                          "<p>caf\u00e9",
		"\xff\xfe<\x00p\x00>\x00\xe9\x00":     "<p>\u00e9",
	} {
		if got := strings.TrimPrefix(string(inUTF8([]byte(content))), byteOrder); got != want {
			t.Errorf("%q becomes %q, want %q", content, got, want)
		}
	}
}

func TestOnlyAnHTMLFileHasTheNameOfAPage(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{"plan.html": true, "PLAN.HTM": true, "a.b.html": true, "plan.html.exe": false, "html": false, "plan.xhtml": false, "": false} {
		if got := HasItsName(name); got != want {
			t.Errorf("%q: %v", name, got)
		}
	}
}

func TestTheFrameNamesOnlyAPlainHost(t *testing.T) {
	t.Parallel()
	for host, want := range map[string]string{
		"hub.example.ts.net":      "http://hub.example.ts.net/api/v1/agent-pages/1/document https://hub.example.ts.net/api/v1/agent-pages/1/document",
		"127.0.0.1:7420":          "http://127.0.0.1:7420/api/v1/agent-pages/1/document https://127.0.0.1:7420/api/v1/agent-pages/1/document",
		"[::1]:7420":              sameHost,
		"a; script-src *":         sameHost,
		"a https://evil.example ": sameHost,
		"":                        sameHost,
	} {
		if got := strings.Join(documentAddresses(host, "/agent-pages/1"), " "); got != want {
			t.Errorf("%q becomes %q, want %q", host, got, want)
		}
	}
}
