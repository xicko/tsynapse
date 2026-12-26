package files

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/lockedpage"
)

func TestAnHTMLFileIsShownAsALockedPage(t *testing.T) {
	t.Parallel()
	const lock = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; base-uri 'none'; form-action 'none'; sandbox allow-scripts; "
	const content = "<!doctype html><title>Plan</title><script>1</script>"
	h := newHarness(t)
	h.service.ShowPagesIn([]string{"http://hub.example.ts.net:7420"})
	page := h.store(`plan"><script>.html`, []byte(content))
	if !page.IsPage || !strings.HasPrefix(page.ViewType, "text/plain") {
		t.Fatalf("the file is %+v", page)
	}
	frame := h.get("/files/" + page.ID + "/page/view?replies=true")
	h.want(frame, http.StatusOK)
	policy := frame.header.Get("Content-Security-Policy")
	if !strings.HasPrefix(policy, lock+"frame-src ") || !strings.Contains(policy, "/api/v1/files/"+page.ID+"/page/document") || !strings.HasSuffix(policy, " http://hub.example.ts.net:7420") {
		t.Errorf("the frame has the policy %q", policy)
	}
	if shell := string(frame.body); !strings.Contains(shell, `sandbox="allow-scripts" src="document?replies=true"`) || strings.Contains(shell, `plan">`) {
		t.Errorf("the frame is %s", shell)
	}
	document := h.get("/files/" + page.ID + "/page/document")
	h.want(document, http.StatusOK)
	if policy := document.header.Get("Content-Security-Policy"); policy != lock+"frame-src 'none'" || string(document.body) != content {
		t.Errorf("the page has the policy %q and is %s", policy, document.body)
	}
	direct, err := h.send(t.Context(), http.MethodGet, "/files/"+page.ID+"/page/document", map[string]string{"Sec-Fetch-Dest": "document"}, nil)
	if err != nil || direct.status != http.StatusForbidden {
		t.Errorf("outside of its frame the page answers %d, %v", direct.status, err)
	}
}

func TestWhatIsNoPageHasNoPageView(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for name, content := range map[string][]byte{
		"plan.txt":     []byte("<!doctype html>"),
		"program.html": []byte("\x7fELF\x02\x01\x01\x00"),
		"empty.html":   {},
		"large.html":   bytes.Repeat([]byte("<p>more</p>\n"), lockedpage.MostBytes/12+1),
	} {
		file := h.store(name, content)
		if file.IsPage {
			t.Errorf("%s counts as a page", name)
		}
		for _, part := range []string{"view", "document"} {
			if got := h.get("/files/" + file.ID + "/page/" + part); got.status != http.StatusUnsupportedMediaType {
				t.Errorf("%s has a %s: %d", name, part, got.status)
			}
		}
	}
	h.want(h.get("/files/0197c0de-0000-7000-8000-000000000001/page/view"), http.StatusNotFound)
}
