package files

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestDownloadHeaders(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "page.html", "mediaType": "text/html", "sizeBytes": 20})
	h.wantAppended(h.append(upload.ID, 0, []byte("<script>1</script>..")), 20, "complete")
	got := h.get("/files/" + upload.ID + "/content")
	h.want(got, http.StatusOK)
	for name, want := range map[string]string{
		"Content-Type":           "application/octet-stream",
		"X-Content-Type-Options": "nosniff",
		"Accept-Ranges":          "bytes",
		"Content-Length":         "20",
		"Content-Range":          "",
		"ETag":                   `"` + hashOf([]byte("<script>1</script>..")) + `"`,
	} {
		if value := got.header.Get(name); value != want {
			t.Errorf("%s = %q, want %q", name, value, want)
		}
	}
	if disposition := got.header.Get("Content-Disposition"); !strings.HasPrefix(disposition, "attachment;") {
		t.Errorf("Content-Disposition = %q", disposition)
	}
}

func TestDownloadRanges(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	file := h.store("a", []byte("0123456789"))
	empty := h.store("b", nil)
	etag := `"` + file.SHA256 + `"`
	cases := map[string]struct {
		rangeHeader  string
		ifRange      string
		status       int
		body         string
		contentRange string
	}{
		"the start":               {rangeHeader: "bytes=0-3", status: 206, body: "0123", contentRange: "bytes 0-3/10"},
		"one byte":                {rangeHeader: "bytes=9-9", status: 206, body: "9", contentRange: "bytes 9-9/10"},
		"an open end":             {rangeHeader: "bytes=7-", status: 206, body: "789", contentRange: "bytes 7-9/10"},
		"everything":              {rangeHeader: "bytes=0-", status: 206, body: "0123456789", contentRange: "bytes 0-9/10"},
		"the last bytes":          {rangeHeader: "bytes=-4", status: 206, body: "6789", contentRange: "bytes 6-9/10"},
		"a suffix past the start": {rangeHeader: "bytes=-99", status: 206, body: "0123456789", contentRange: "bytes 0-9/10"},
		"an end past the file":    {rangeHeader: "bytes=8-99999999999999999999", status: 206, body: "89", contentRange: "bytes 8-9/10"},
		"another spelling":        {rangeHeader: "Bytes=1-2", status: 206, body: "12", contentRange: "bytes 1-2/10"},
		"a start past the file":   {rangeHeader: "bytes=10-", status: 416, contentRange: "bytes */10"},
		"a start past any file":   {rangeHeader: "bytes=99999999999999999999-", status: 416, contentRange: "bytes */10"},
		"no last bytes":           {rangeHeader: "bytes=-0", status: 416, contentRange: "bytes */10"},
		"two ranges":              {rangeHeader: "bytes=0-1,4-5", status: 200, body: "0123456789"},
		"a backwards range":       {rangeHeader: "bytes=5-2", status: 200, body: "0123456789"},
		"a signed range":          {rangeHeader: "bytes=+1-2", status: 200, body: "0123456789"},
		"another unit":            {rangeHeader: "lines=0-1", status: 200, body: "0123456789"},
		"nonsense":                {rangeHeader: "bytes=-", status: 200, body: "0123456789"},
		"the same file":           {rangeHeader: "bytes=4-5", ifRange: etag, status: 206, body: "45", contentRange: "bytes 4-5/10"},
		"another file":            {rangeHeader: "bytes=4-5", ifRange: `"other"`, status: 200, body: "0123456789"},
		"a weak validator":        {rangeHeader: "bytes=4-5", ifRange: "W/" + etag, status: 200, body: "0123456789"},
		"a date":                  {rangeHeader: "bytes=40-", ifRange: "Tue, 22 Dec 2026 09:00:00 GMT", status: 200, body: "0123456789"},
		"a validator alone":       {ifRange: etag, status: 200, body: "0123456789"},
	}
	for name, testCase := range cases {
		headers := map[string]string{}
		if testCase.rangeHeader != "" {
			headers["Range"] = testCase.rangeHeader
		}
		if testCase.ifRange != "" {
			headers["If-Range"] = testCase.ifRange
		}
		got := h.call(http.MethodGet, "/files/"+file.ID+"/content", headers, nil)
		h.want(got, testCase.status)
		if testCase.status < 400 && string(got.body) != testCase.body {
			t.Errorf("%s: body = %q, want %q", name, got.body, testCase.body)
		}
		if value := got.header.Get("Content-Range"); value != testCase.contentRange {
			t.Errorf("%s: Content-Range = %q, want %q", name, value, testCase.contentRange)
		}
	}
	h.want(h.call(http.MethodGet, "/files/"+empty.ID+"/content", map[string]string{"Range": "bytes=0-"}, nil), http.StatusOK)
}

func TestHostileNames(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	names := []string{
		"../../../etc/passwd",
		"/etc/passwd",
		`..\..\windows\system32`,
		"..",
		".tsynapse",
		"a\r\nSet-Cookie: x=1",
		`quo"te; filename="evil.exe`,
		"100% ünïcödé 文件 🎉.txt",
		"%2e%2e%2f",
		"semi;colon='x'.txt",
		"plus+ampersand&.txt",
		"\u202egnp.exe",
		"tab\tand\x7fdelete\x01",
		" ",
		strings.Repeat("文", 255),
	}
	for _, name := range names {
		file := h.store(name, []byte(name))
		if file.Name != name {
			t.Errorf("the name %q became %q", name, file.Name)
		}
		got := h.get("/files/" + file.ID + "/content")
		h.want(got, http.StatusOK)
		if string(got.body) != name || got.header.Get("Set-Cookie") != "" {
			t.Errorf("%q: unexpected response %q %v", name, got.body, got.header)
		}
		disposition, parameters, err := mime.ParseMediaType(got.header.Get("Content-Disposition"))
		if err != nil || disposition != "attachment" || parameters["filename"] != name {
			t.Errorf("%q came back as %q %q, %v", name, disposition, parameters, err)
		}
		plain, _, _ := strings.Cut(got.header.Get("Content-Disposition"), "; filename*=")
		if strings.ContainsFunc(plain, func(character rune) bool { return character < ' ' || character > '~' }) || strings.Count(plain, `"`) != 2 {
			t.Errorf("%q has the plain form %q", name, plain)
		}
	}
	for _, stored := range h.storedFiles() {
		if len(stored) != 36 {
			t.Errorf("a name reached the disk: %q", stored)
		}
	}
	outside, err := os.ReadDir(h.directory + "/..")
	if err != nil || len(outside) != 1 {
		t.Fatalf("files outside the directory: %v, %v", outside, err)
	}
}

func TestDeleteFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(8<<20, 1)
	file := h.store("a", content)
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, h.url+"/files/"+file.ID+"/content", nil)
	if err != nil {
		t.Fatal(err)
	}
	download, err := h.client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Body.Close()

	h.want(h.remove("/files/"+file.ID), http.StatusNoContent)
	if rest, err := io.ReadAll(download.Body); err != nil || hashOf(rest) != file.SHA256 {
		t.Fatalf("a running download broke after %d bytes: %v", len(rest), err)
	}
	h.wantOnDisk(file.ID, false)
	for _, path := range []string{"/files/" + file.ID, "/files/" + file.ID + "/content", "/uploads/" + file.ID} {
		h.want(h.get(path), http.StatusNotFound)
	}
	h.want(h.remove("/files/"+file.ID), http.StatusNotFound)
	if h.events.count(events.FileDeleted, file.ID) != 1 {
		t.Fatal("the deletion was not published once")
	}
}

func TestDeleteWorksWhenTheContentIsGone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	file := h.store("a", pattern(10, 1))
	if err := os.Remove(h.path(file.ID)); err != nil {
		t.Fatal(err)
	}
	h.want(h.get("/files/"+file.ID+"/content"), http.StatusNotFound)
	h.want(h.remove("/files/"+file.ID), http.StatusNoContent)
	h.want(h.get("/files/"+file.ID), http.StatusNotFound)
}

func TestHandlersNeedNoParticularRouter(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := coretest.Serve(t, h.service, coretest.Caller)
	created := api.Post("/uploads", map[string]any{"name": "a", "sizeBytes": 4})
	coretest.WantStatus(t, created.Code, http.StatusCreated)
	id := coretest.Decode[Upload](t, created.Body.Bytes()).ID
	appended := api.Patch("/uploads/"+id, "Content-Type: "+chunkType, "Upload-Offset: 0", strings.NewReader("abcd"))
	coretest.WantStatus(t, appended.Code, http.StatusNoContent)
	downloaded := api.Get("/files/"+id+"/content", "Range: bytes=1-2")
	coretest.WantStatus(t, downloaded.Code, http.StatusPartialContent)
	if downloaded.Body.String() != "bc" {
		t.Fatalf("body = %q, want bc", downloaded.Body)
	}
}

const smallestSteadyBuffer = 64 << 10

func (h *harness) startDownload(id string) net.Conn {
	h.t.Helper()
	connection := h.dial()
	if err := connection.(*net.TCPConn).SetReadBuffer(smallestSteadyBuffer); err != nil {
		h.t.Fatal(err)
	}
	h.speak(connection, http.MethodGet, "/files/"+id+"/content", nil)
	return connection
}

func TestAnUnreadDownloadEnds(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	log := &printedtest.Buffer{}
	h.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h.restart()
	content := pattern(16<<20, 1)
	file := h.store("a", content)
	h.service.idle = 300 * time.Millisecond
	response := h.hear(h.startDownload(file.ID))
	until.True(t, "the hub gives up", func() bool { return strings.Contains(log.String(), "a download ended early") })
	received, err := io.ReadAll(response.Body)
	if err == nil || errors.Is(err, os.ErrDeadlineExceeded) || len(received) >= len(content) || !bytes.HasPrefix(content, received) {
		t.Fatalf("received %d bytes, %v; want an early end", len(received), err)
	}
	h.wantOnDisk(file.ID, true)
}

func TestASlowDownloadIsNotStalled(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(28<<20, 1)
	file := h.store("a", content)
	h.service.idle = 5 * time.Second
	response := h.hear(h.startDownload(file.ID))
	received := bytes.Buffer{}
	begin := time.Now()
	for range 28 {
		if _, err := io.CopyN(&received, response.Body, 1<<20); err != nil {
			t.Fatalf("after %d bytes: %v", received.Len(), err)
		}
		<-time.After(350 * time.Millisecond)
	}
	if took := time.Since(begin); took <= h.service.idle {
		t.Fatalf("the download took %s, which proves nothing about the limit of %s", took, h.service.idle)
	}
	if !bytes.Equal(received.Bytes(), content) {
		t.Fatal("the content changed on the way")
	}
}

func TestAConnectionOutlivesADownload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	file := h.store("a", []byte("abc"))
	h.service.idle = 200 * time.Millisecond
	connection := h.dial()
	reader := bufio.NewReader(connection)
	ask := func(path string) string {
		h.speak(connection, http.MethodGet, path, nil)
		response, err := http.ReadResponse(reader, nil)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("%s: status = %d, %v", path, response.StatusCode, err)
		}
		return string(body)
	}
	if body := ask("/files/" + file.ID + "/content"); body != "abc" {
		t.Fatalf("body = %q, want abc", body)
	}
	<-time.After(2 * h.service.idle)
	ask("/files/" + file.ID)
}

func TestStoppingEndsADownload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	server := httpx.NewServer(h.handlerFor(coretest.Caller))
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	h.url = "http://" + listener.Addr().String() + httpx.BasePath
	file := h.store("a", pattern(16<<20, 1))
	stop := h.run()
	response := h.hear(h.startDownload(file.ID))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}

	stop()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		t.Fatalf("the server did not stop: %v", err)
	}
	if err := until.Received(t, served); !errors.Is(err, http.ErrServerClosed) {
		t.Fatal(err)
	}
}
