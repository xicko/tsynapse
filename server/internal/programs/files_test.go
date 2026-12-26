package programs

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
)

const packedName = "tsyn-linux-amd64"

func pack(t *testing.T, content []byte) []byte {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

func packedRelease(t *testing.T) (handler http.Handler, whole, packed []byte, checksum string) {
	t.Helper()
	directory := releaseOf(t, everyProgram())
	path := filepath.Join(directory, packedName)
	whole = contentOf(packedName)
	packed = pack(t, whole)
	write(t, path+packedSuffix, packed, 0o644)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	return serveFrom(t, directory), whole, packed, checksumOf(whole)
}

func ask(t *testing.T, handler http.Handler, name string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, httpx.BasePath+"/programs/"+name, nil)
	request.Host = hubHost
	for key, value := range header {
		request.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestAPackedProgramTravelsPacked(t *testing.T) {
	t.Parallel()
	handler, whole, packed, checksum := packedRelease(t)
	response := ask(t, handler, packedName, map[string]string{"Accept-Encoding": "gzip"})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if !bytes.Equal(response.Body.Bytes(), packed) {
		t.Fatalf("%d bytes arrived, want the %d packed ones", response.Body.Len(), len(packed))
	}
	reader, err := gzip.NewReader(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if content, err := io.ReadAll(reader); err != nil || !bytes.Equal(content, whole) {
		t.Fatalf("the program is another one after it was unpacked: %v", err)
	}
	for name, want := range map[string]string{
		"Content-Encoding": "gzip", "Content-Length": strconv.Itoa(len(packed)), "Vary": "Accept-Encoding",
		"ETag": `"` + checksum + `-gzip"`, "Content-Type": "application/octet-stream",
	} {
		if got := response.Header().Get(name); got != want {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}
}

func TestAnOlderComputerGetsAPackedProgramWhole(t *testing.T) {
	t.Parallel()
	handler, whole, _, checksum := packedRelease(t)
	last := strconv.Itoa(len(whole) - 1)
	for name, test := range map[string]struct {
		header map[string]string
		status int
		want   []byte
	}{
		"without a word":         {nil, http.StatusOK, whole},
		"with another encoding":  {map[string]string{"Accept-Encoding": "identity"}, http.StatusOK, whole},
		"after it broke off":     {map[string]string{"Range": "bytes=40-", "If-Range": `"` + checksum + `"`}, http.StatusPartialContent, whole[40:]},
		"a part, also with gzip": {map[string]string{"Range": "bytes=40-", "Accept-Encoding": "gzip"}, http.StatusPartialContent, whole[40:]},
		"the end":                {map[string]string{"Range": "bytes=-7"}, http.StatusPartialContent, whole[len(whole)-7:]},
		"of another release":     {map[string]string{"Range": "bytes=40-", "If-Range": `"` + checksum + `-gzip"`}, http.StatusOK, whole},
		"two parts, backwards":   {map[string]string{"Range": "bytes=" + last + "-" + last + ",0-0"}, http.StatusOK, whole},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			response := ask(t, handler, packedName, test.header)
			coretest.WantStatus(t, response.Code, test.status)
			if !bytes.Equal(response.Body.Bytes(), test.want) {
				t.Fatalf("%d bytes arrived, want %d", response.Body.Len(), len(test.want))
			}
			if response.Header().Get("Content-Encoding") != "" || response.Header().Get("ETag") != `"`+checksum+`"` || response.Header().Get("Content-Length") != strconv.Itoa(len(test.want)) {
				t.Fatalf("the headers are %v", response.Header())
			}
		})
	}
	coretest.WantStatus(t, ask(t, handler, packedName+packedSuffix, nil).Code, http.StatusNotFound)
}

func TestADamagedPackedProgramEndsTheAnswerEarly(t *testing.T) {
	t.Parallel()
	directory := releaseOf(t, everyProgram())
	whole := contentOf(packedName)
	packed := pack(t, whole)
	write(t, filepath.Join(directory, packedName+packedSuffix), packed[:len(packed)/2], 0o644)
	server := httptest.NewServer(serveFrom(t, directory))
	defer server.Close()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+httpx.BasePath+"/programs/"+packedName, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Accept-Encoding", "identity")
	response, err := (&http.Client{Timeout: time.Minute}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if content, err := io.ReadAll(response.Body); err == nil {
		t.Fatalf("%d of %d bytes look like a whole program", len(content), len(whole))
	}
}
