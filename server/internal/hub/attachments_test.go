package hub

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func upload(t *testing.T, handler http.Handler, name string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	request := requestTo(t, http.MethodPost, "/agent-attachments?name="+name, string(content))
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("Content-Length", strconv.Itoa(len(content)))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func (h livingHub) keepPicture(t *testing.T) (id string, picture []byte) {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewGray(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	uploaded := upload(t, h.handlerFor(owner), "shot.png", encoded.Bytes())
	coretest.WantStatus(t, uploaded.Code, http.StatusCreated)
	return coretest.Decode[agents.AgentAttachment](t, uploaded.Body.Bytes()).ID, encoded.Bytes()
}

func TestOnlyDevicesThatMayUseTheHubReachAttachments(t *testing.T) {
	t.Parallel()
	hub := newLivingHub(t)
	id, picture := hub.keepPicture(t)
	path := "/agent-attachments/" + id + "/content"
	shown := computer{tailnet: hub.tailnet, caller: desk}.ask(t, http.MethodGet, path, "", nil)
	if shown.status != http.StatusOK || !bytes.Equal(shown.body, picture) || shown.header.Get("Content-Type") != "image/png" {
		t.Fatalf("%d with %d bytes of %s", shown.status, len(shown.body), shown.header.Get("Content-Type"))
	}
	guest := identity.Caller{Login: "guest@example.com", DeviceID: "nGUEST3CNTRL", DeviceName: "guest.example.ts.net"}
	refusing, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       hub.hub.logger,
		Resolver:     identity.Fixed{Caller: guest},
		Policy:       identity.Policy{Logins: []string{owner.Login}},
		AllowedHosts: []string{"127.0.0.1"},
		Modules:      hub.hub.modules,
	})
	recorder := httptest.NewRecorder()
	refusing.ServeHTTP(recorder, requestTo(t, http.MethodGet, path, ""))
	coretest.WantStatus(t, recorder.Code, http.StatusForbidden)
	coretest.WantStatus(t, upload(t, refusing, "shot.png", picture).Code, http.StatusForbidden)
}

func TestAPageNeverRunsOnTheHub(t *testing.T) {
	t.Parallel()
	hub := newLivingHub(t)
	for _, page := range []string{"<html><script>alert(1)</script></html>", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`} {
		uploaded := upload(t, hub.handlerFor(owner), "shot.png", []byte(page))
		coretest.WantStatus(t, uploaded.Code, http.StatusCreated)
		id := coretest.Decode[agents.AgentAttachment](t, uploaded.Body.Bytes()).ID
		header := computer{tailnet: hub.tailnet, caller: owner}.ask(t, http.MethodGet, "/agent-attachments/"+id+"/content", "", nil).header
		if header.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(header.Get("Content-Disposition"), "attachment") ||
			header.Get("X-Content-Type-Options") != "nosniff" || header.Get("Content-Security-Policy") != "default-src 'none'; sandbox" {
			t.Fatalf("a page comes with %v", header)
		}
	}
}

func TestAnUploadTooLargeForTheHubIsRefused(t *testing.T) {
	t.Parallel()
	hub := newLivingHub(t)
	refused := upload(t, hub.handlerFor(owner), "movie.mov", make([]byte, 50<<20+1))
	coretest.WantStatus(t, refused.Code, http.StatusRequestEntityTooLarge)
	stored, err := filepath.Glob(filepath.Join(hub.filesDir, "*-*-*"))
	if err != nil || len(stored) != 0 {
		t.Fatalf("%v stays, %v", stored, err)
	}
	coretest.WantStatus(t, upload(t, hub.handlerFor(owner), "movie.mov", make([]byte, 50<<20)).Code, http.StatusCreated)
}
