package files

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestTheTypeComesFromTheContent(t *testing.T) {
	t.Parallel()
	const box = "\x00\x00\x00\x18ftyp"
	cases := map[string]struct {
		name, content, want string
	}{
		"a picture":                    {name: "a", content: "\x89PNG\x0D\x0A\x1A\x0A", want: "image/png"},
		"a photo":                      {name: "a.txt", content: "\xFF\xD8\xFF\xE0", want: "image/jpeg"},
		"a photo of a phone":           {name: "a.heic", content: box + "heic\x00\x00\x00\x00mif1heic", want: "image/heic"},
		"a small picture":              {name: "a.avif", content: box + "avif\x00\x00\x00\x00", want: "image/avif"},
		"a video":                      {name: "a.mp4", content: box + "isom\x00\x00\x02\x00isomavc1", want: "video/mp4"},
		"a video of a phone":           {name: "a.mov", content: box + "qt  \x00\x00\x00\x00qt  ", want: "video/quicktime"},
		"a video of a browser":         {name: "a.webm", content: "\x1A\x45\xDF\xA3\x9F\x42\x82\x84webm", want: "video/webm"},
		"a video in another box":       {name: "a.mkv", content: "\x1A\x45\xDF\xA3\x9F\x42\x82\x88matroska", want: "video/x-matroska"},
		"a sound in the same box":      {name: "a.m4a", content: box + "M4A \x00\x00\x00\x00mp42", want: "audio/mp4"},
		"a sound with a label":         {name: "a.mp3", content: "ID3\x03\x00", want: "audio/mpeg"},
		"a sound without a label":      {name: "A.MP3", content: "\xFF\xFB\x90\x00", want: "audio/mpeg"},
		"a sound without losses":       {name: "a.flac", content: "fLaC\x00\x00\x00\x22", want: "audio/flac"},
		"a free sound":                 {name: "a.ogg", content: "OggS\x00\x02", want: "audio/ogg"},
		"a document":                   {name: "a.pdf", content: "%PDF-1.7", want: "application/pdf"},
		"a text":                       {name: "a.go", content: "package files", want: "text/plain; charset=utf-8"},
		"nothing":                      {name: "a", content: "", want: "text/plain; charset=utf-8"},
		"a page that claims to be one": {name: "a.jpg", content: "<!DOCTYPE html><script>1</script>", want: "text/plain; charset=utf-8"},
		"a drawing with a script":      {name: "a.svg", content: `<?xml version="1.0"?><svg><script>1</script></svg>`, want: "text/plain; charset=utf-8"},
		"an archive":                   {name: "a.png", content: "PK\x03\x04"},
		"a program":                    {name: "a.mp3", content: "\xCF\xFA\xED\xFE\x00\x00"},
		"a frame without an ending":    {name: "a.bin", content: "\xFF\xFB\x90\x00"},
	}
	for name, testCase := range cases {
		got, found := viewedAs(testCase.name, []byte(testCase.content))
		if found != (testCase.want != "") || (found && got != testCase.want) {
			t.Errorf("%s is shown as %q, %t, want %q", name, got, found, testCase.want)
		}
	}
}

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
