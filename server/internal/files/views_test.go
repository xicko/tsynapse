package files

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestLookingAtAFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	picture := h.store("photo.html", []byte("\x89PNG\x0D\x0A\x1A\x0A0123456789"))
	path := "/files/" + picture.ID + "/view"
	got := h.get(path)
	h.want(got, http.StatusOK)
	etag := `"` + picture.SHA256 + `"`
	for name, want := range map[string]string{
		"Content-Type":            "image/png",
		"Content-Disposition":     `inline; filename="photo.html"; filename*=UTF-8''photo.html`,
		"Content-Security-Policy": "default-src 'none'; sandbox",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
		"Cache-Control":           "private, no-cache",
		"Accept-Ranges":           "bytes",
		"ETag":                    etag,
	} {
		if value := got.header.Get(name); value != want {
			t.Errorf("%s = %q, want %q", name, value, want)
		}
	}
	part := h.call(http.MethodGet, path, map[string]string{"Range": "bytes=8-10"}, nil)
	h.want(part, http.StatusPartialContent)
	if string(part.body) != "012" || part.header.Get("Content-Type") != "image/png" {
		t.Errorf("a part is %q of the type %q", part.body, part.header.Get("Content-Type"))
	}
	same := h.call(http.MethodGet, path, map[string]string{"If-None-Match": etag}, nil)
	h.want(same, http.StatusNotModified)
	if len(same.body) != 0 || same.header.Get("ETag") != etag {
		t.Errorf("an unchanged file came as %q with the ETag %q", same.body, same.header.Get("ETag"))
	}
	h.want(h.call(http.MethodGet, path, map[string]string{"Range": "bytes=99-"}, nil), http.StatusRequestedRangeNotSatisfiable)
	h.want(h.get("/files/"+uuid.NewString()+"/view"), http.StatusNotFound)
}

func TestNoViewOfOtherFiles(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	archive := h.store("photo.png", []byte("PK\x03\x04"))
	h.want(h.get("/files/"+archive.ID+"/view"), http.StatusUnsupportedMediaType)
	document := h.store("a.pdf", []byte("%PDF-1.7"))
	got := h.get("/files/" + document.ID + "/view")
	h.want(got, http.StatusOK)
	if policy := got.header.Get("Content-Security-Policy"); strings.Contains(policy, "sandbox") {
		t.Errorf("a PDF comes with %q, with which Chrome does not show it", policy)
	}
}
