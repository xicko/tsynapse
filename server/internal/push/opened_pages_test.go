package push

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestAPageIsOfferedOnOneComputer(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.register(t, map[string]string{"n1": "phone"})
	now := time.Now()
	running.dependencies.Now = func() time.Time { return now }
	running.UseDevices(&coretest.Devices{Items: []core.Device{{ID: "n1", Name: "phone", OwnName: "Pixel"}}})
	running.start(t)
	phone := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n1", DeviceName: "phone"})
	desk := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n2", DeviceName: "desk"})
	laptop := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n3", DeviceName: "laptop"})
	page := map[string]any{"url": "https://example.com/a?b=c#d"}
	computers := func() []MessageComputer {
		t.Helper()
		answer := phone.Get("/message-computers")
		coretest.WantStatus(t, answer.Code, http.StatusOK)
		return coretest.Decode[MessageComputerList](t, answer.Body.Bytes()).Items
	}

	if found := computers(); len(found) != 0 {
		t.Fatalf("before a computer asked for messages there are %+v", found)
	}
	coretest.WantStatus(t, phone.Post("/devices/n2/opened-pages", page).Code, http.StatusConflict)
	wantAnnounced(t, desk)
	wantAnnounced(t, laptop)
	if found := computers(); len(found) != 2 || found[0].DeviceID != "n2" || found[1].DeviceID != "n3" {
		t.Fatalf("the computers are %+v", found)
	}

	coretest.WantStatus(t, phone.Post("/devices/n2/opened-pages", page).Code, http.StatusAccepted)
	wantAnnounced(t, laptop)
	found := announcedOn(t, desk)
	if len(found) != 1 || found[0].Title != "A page from Pixel" || found[0].Body != page["url"] || found[0].Data["url"] != page["url"] || found[0].Category != string(core.CategoryPage) {
		t.Fatalf("the computer finds %+v", found)
	}
	running.finish(t)
	if pushed, sent := running.fcm.tokens(), running.ntfy.sent(); len(pushed) != 0 || len(sent) != 0 {
		t.Fatalf("phones got %v and ntfy got %+v", pushed, sent)
	}

	now = now.Add(forgottenAfter + time.Hour)
	if found := computers(); len(found) != 0 {
		t.Fatalf("after months without a word there are %+v", found)
	}
}

func TestOnlyWebPagesAreOffered(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"https://example.com":                   "https://example.com",
		"HTTP://Example.com:8080/a b":           "http://Example.com:8080/a%20b",
		"http://localhost:3000/":                "http://localhost:3000/",
		"http://[fd7a:115c:a1e0::1]:7420/files": "http://[fd7a:115c:a1e0::1]:7420/files",
		"https://bücher.example/ü":              "https://xn--bcher-kva.example/%C3%BC",
		"https://exаmple.com/":                  "https://xn--exmple-4nf.com/",
		"example.com":                           "",
		"https://":                              "",
		"https://me:secret@example.com":         "",
		"https://example.com@evil.example":      "",
		"file:///etc/passwd":                    "",
		"javascript:alert(1)":                   "",
		"vnc://desk":                            "",
		"https:example.com":                     "",
		"https://example.com/\nnext":            "",
		"":                                      "",
	} {
		if got, err := pageAt(text); got != want || (err == nil) != (want != "") {
			t.Errorf("%q gives %q, %v, want %q", text, got, err, want)
		}
	}
	if got, err := pageAt(" https://example.com\n"); err != nil || got != "https://example.com" {
		t.Errorf("an address between spaces gives %q, %v", got, err)
	}
	if got, err := pageAt("https://" + strings.Repeat("ü", 300) + ".example"); err == nil {
		t.Errorf("a name that is too long gives %q", got)
	}
}
