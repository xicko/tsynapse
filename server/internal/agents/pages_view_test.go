package agents

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const locked = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; base-uri 'none'; form-action 'none'; sandbox allow-scripts; "

func (b *bench) shownPage(content string) string {
	b.t.Helper()
	id := b.sentBy(workshop, []byte(content))
	if answer := b.shows(workshop, b.startOne(), nodelink.AgentPageShown{AttachmentID: id, Title: `"><script>alert(1)</script>`}); answer.Failed {
		b.t.Fatal(answer.Text)
	}
	return id
}

func (b *bench) got(path string, headers ...any) *httptest.ResponseRecorder {
	b.t.Helper()
	response := b.phone.Get(path, headers...)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return response
}

func TestAPageIsLockedInItsFrame(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Dependencies.Config.AllowedOrigins = []string{"tauri://localhost"}
	b.serve()
	b.service.ShowPagesIn([]string{"http://hub.example.ts.net:7420"})
	id := b.shownPage(planPage)
	frame, document := b.got("/agent-pages/"+id+"/view", "Host: example.com"), b.got("/agent-pages/"+id+"/document")
	for name, test := range map[string]struct {
		header http.Header
		want   map[string]string
	}{
		"the frame": {frame.Header(), map[string]string{
			"Connection-Allowlist": "(response-origin)",
			"Content-Security-Policy": locked + "frame-src http://example.com/api/v1/agent-pages/" + id + "/document https://example.com/api/v1/agent-pages/" + id +
				"/document; frame-ancestors 'self' tauri://localhost http://hub.example.ts.net:7420",
		}},
		"the page": {document.Header(), map[string]string{"Connection-Allowlist": "()", "Content-Security-Policy": locked + "frame-src 'none'"}},
	} {
		for header, want := range map[string]string{
			"Cache-Control": "no-store", "Content-Type": "text/html; charset=utf-8", "Permissions-Policy": pageFeatures,
			"Referrer-Policy": "no-referrer", "X-Content-Type-Options": "nosniff", "X-DNS-Prefetch-Control": "off",
		} {
			test.want[header] = want
		}
		for header, want := range test.want {
			if got := test.header.Get(header); got != want {
				t.Errorf("%s has %s = %q, want %q", name, header, got, want)
			}
		}
	}
	if document.Body.String() != planPage {
		t.Fatalf("the page is %q", document.Body)
	}
	shell := frame.Body.String()
	if !strings.Contains(shell, `sandbox="allow-scripts" src="document"`) || strings.Contains(shell, "<script") {
		t.Fatalf("the frame is %s", shell)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-pages/"+id+"/document", "Sec-Fetch-Dest: document").Code, http.StatusForbidden)
	b.got("/agent-pages/"+id+"/document", "Sec-Fetch-Dest: iframe")
}

func TestAPageOffersATextOnlyWhenTheAppAsks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.shownPage(byteOrder + planPage)
	shell, document := b.got("/agent-pages/"+id+"/view?replies=true").Body.String(), b.got("/agent-pages/"+id+"/document?replies=true")
	if !strings.Contains(shell, `src="document?replies=true"`) || strings.Count(shell, "<script") != 1 || strings.Contains(shell, "alert(1)</script>") {
		t.Fatalf("the frame is %s", shell)
	}
	if document.Body.String() != pageReplies+planPage || document.Header().Get("Content-Security-Policy") != locked+"frame-src 'none'" {
		t.Fatalf("the page is %s", document.Body)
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
		if got := strings.Join(documentAddresses(host, "1"), " "); got != want {
			t.Errorf("%q becomes %q, want %q", host, got, want)
		}
	}
}
