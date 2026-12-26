package lockedpage

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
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

func TestATitleStaysATitle(t *testing.T) {
	t.Parallel()
	for _, title := range []string{
		"the plan", `</title><script>alert(1)</script>`, `"><script>alert(1)</script>`, `' onload='alert(1)`, "A &amp; B", "{{relay}}", "{{title}}",
	} {
		for passesReplies, scripts := range map[bool]int{false: 0, true: 1} {
			page, err := html.Parse(strings.NewReader(frameOf(title, passesReplies)))
			if err != nil {
				t.Fatal(err)
			}
			found := map[string]int{}
			for element := range page.Descendants() {
				found[element.Data]++
				switch element.Data {
				case "title":
					if got := element.FirstChild.Data; got != title {
						t.Errorf("the title is %q, want %q", got, title)
					}
				case "iframe":
					if len(element.Attr) != 3 || element.Attr[2].Val != title {
						t.Errorf("the frame for %q has %+v", title, element.Attr)
					}
				}
			}
			if found["title"] != 1 || found["iframe"] != 1 || found["script"] != scripts {
				t.Errorf("the frame for %q holds %v", title, found)
			}
		}
	}
}
