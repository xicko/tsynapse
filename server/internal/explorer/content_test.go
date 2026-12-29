package explorer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type contentBench struct {
	*testing.T

	service *Service
	content []byte
	name    string
	sends   func(asked nodelink.ExplorerRead) io.Reader
	posted  chan int
}

func newContentBench(t *testing.T, name string, content []byte) *contentBench {
	t.Helper()
	b := &contentBench{T: t, name: name, content: content, posted: make(chan int, 64)}
	b.sends = func(asked nodelink.ExplorerRead) io.Reader {
		return bytes.NewReader(b.content[asked.Offset : asked.Offset+asked.Length])
	}
	fixture := coretest.New(nil)
	fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodExplorerOpen: func(string, any) (any, error) {
			return nodelink.ExplorerOpened{Name: b.name, SizeBytes: int64(len(b.content)), Version: "v1", Start: b.content[:min(512, len(b.content))]}, nil
		},
		nodelink.MethodExplorerRead: func(nodeID string, parameters any) (any, error) {
			asked, _ := parameters.(nodelink.ExplorerRead)
			go func() { b.posted <- b.post(nodeID, asked.Ticket, asked.Length, b.sends(asked)) }()
			return struct{}{}, nil
		},
	}
	b.service = New(fixture.Dependencies)
	return b
}

func (b *contentBench) serve(caller identity.Caller) *httptest.Server {
	handler, _ := httpx.NewRouter(httpx.Options{
		Version: "test", Logger: b.service.dependencies.Logger, Resolver: identity.Fixed{Caller: caller},
		Policy:       identity.Policy{Logins: []string{coretest.Caller.Login}, Tags: []string{"tag:server"}},
		AllowedHosts: []string{"127.0.0.1"}, Modules: []core.Module{b.service},
	})
	server := httptest.NewServer(handler)
	b.Cleanup(server.Close)
	return server
}

func (b *contentBench) post(deviceID, ticket string, length int64, content io.Reader) int {
	server := b.serve(identity.Caller{DeviceID: deviceID, Tags: []string{"tag:server"}})
	request, err := http.NewRequestWithContext(context.WithoutCancel(b.Context()), http.MethodPost, server.URL+httpx.BasePath+"/explorer/tickets/"+ticket, content)
	if err != nil {
		return 0
	}
	request.ContentLength = length
	answer, err := server.Client().Do(request)
	if err != nil {
		return 0
	}
	_ = answer.Body.Close()
	return answer.StatusCode
}

func (b *contentBench) get(query string, header map[string]string) (*http.Response, []byte, error) {
	b.Helper()
	server := b.serve(coretest.Caller)
	request, err := http.NewRequestWithContext(b.Context(), http.MethodGet, server.URL+httpx.BasePath+"/explorer/content?deviceId=n7&placeId=home&path=a"+query, nil)
	if err != nil {
		b.Fatal(err)
	}
	for name, value := range header {
		request.Header.Set(name, value)
	}
	answer, err := server.Client().Do(request)
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = answer.Body.Close() }()
	content, err := io.ReadAll(answer.Body)
	return answer, content, err
}

func TestAFileComesFromItsDevice(t *testing.T) {
	t.Parallel()
	large := bytes.Repeat([]byte("0123456789abcdef"), 1<<16)
	b := newContentBench(t, "large.bin", large)
	answer, content, err := b.get("", nil)
	if err != nil || answer.StatusCode != http.StatusOK || !bytes.Equal(content, large) || answer.Header.Get("ETag") != `"v1"` || !strings.HasPrefix(answer.Header.Get("Content-Disposition"), "attachment") {
		t.Errorf("the file is %d with %d bytes, %v, %v", answer.StatusCode, len(content), answer.Header, err)
	}
	if status := until.Received(t, b.posted); status != http.StatusNoContent {
		t.Errorf("the device hears %d", status)
	}
	answer, content, err = b.get("", map[string]string{"Range": "bytes=16-19"})
	if err != nil || answer.StatusCode != http.StatusPartialContent || string(content) != "0123" || answer.Header.Get("Content-Range") != "bytes 16-19/1048576" {
		t.Errorf("the range is %d %q, %v, %v", answer.StatusCode, content, answer.Header, err)
	}
	if answer, _, _ := b.get("", map[string]string{"Range": "bytes=99999999-"}); answer.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Errorf("a range after the end is %d", answer.StatusCode)
	}
	b.content = nil
	if answer, content, err := b.get("", nil); err != nil || answer.StatusCode != http.StatusOK || len(content) != 0 {
		t.Errorf("an empty file is %d with %d bytes, %v", answer.StatusCode, len(content), err)
	}
	if len(b.service.tickets.waiting)+len(b.service.tickets.open) != 0 {
		t.Errorf("%d tickets are left", len(b.service.tickets.waiting))
	}
}

func TestOnlyWhatRunsNothingIsShown(t *testing.T) {
	t.Parallel()
	for name, step := range map[string]struct {
		content, mediaType string
		status             int
	}{
		"page.html": {"<!doctype html><script>alert(1)</script>", "text/plain; charset=utf-8", http.StatusOK},
		"a.svg":     {`<svg xmlns="http://www.w3.org/2000/svg"><script>1</script></svg>`, "text/plain; charset=utf-8", http.StatusOK},
		"a.pdf":     {"%PDF-1.7", "application/pdf", http.StatusOK},
		"a.exe":     {"MZ\x00\x01\x02\x03", "application/problem+json", http.StatusUnsupportedMediaType},
	} {
		b := newContentBench(t, name, []byte(step.content))
		answer, content, _ := b.get("&view=true", nil)
		if answer.StatusCode != step.status || answer.Header.Get("Content-Type") != step.mediaType || step.status == http.StatusOK && answer.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s is %d %v %s", name, answer.StatusCode, answer.Header, content)
		}
	}
	b := newContentBench(t, "a.txt", []byte("text"))
	if answer, _, _ := b.get("&view=true", map[string]string{"If-None-Match": `"v1"`}); answer.StatusCode != http.StatusNotModified {
		t.Errorf("a file that is known is %d", answer.StatusCode)
	}
}

func TestATicketIsGoodForOneDeviceAndOneFile(t *testing.T) {
	t.Parallel()
	b := newContentBench(t, "a", []byte("content"))
	ticket, wanted, err := b.service.tickets.issue("n7", 7)
	if err != nil {
		t.Fatal(err)
	}
	for name, status := range map[string]int{
		"another device": b.post("n8", ticket, 7, strings.NewReader("content")),
		"another length": b.post("n7", ticket, 6, strings.NewReader("conten")),
		"no ticket":      b.post("n7", "guessed", 7, strings.NewReader("content")),
	} {
		if status != http.StatusNotFound {
			t.Errorf("%s = %d", name, status)
		}
	}
	first := make(chan int, 1)
	go func() { first <- b.post("n7", ticket, 7, strings.NewReader("content")) }()
	content, err := wanted.wait(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if status := b.post("n7", ticket, 7, strings.NewReader("content")); status != http.StatusNotFound {
		t.Errorf("a ticket that was used = %d", status)
	}
	if got, err := io.ReadAll(content); err != nil || string(got) != "content" {
		t.Errorf("the content is %q, %v", got, err)
	}
	wanted.finish()
	if status := until.Received(t, first); status != http.StatusNoContent {
		t.Errorf("the device hears %d", status)
	}
}

type brokenOff struct{}

func (brokenOff) Read([]byte) (int, error) { return 0, errors.New("the disk was taken out") }

func TestAFileThatBreaksOffIsNotTakenForWhole(t *testing.T) {
	t.Parallel()
	b := newContentBench(t, "a.bin", bytes.Repeat([]byte("x"), 1<<20))
	b.sends = func(nodelink.ExplorerRead) io.Reader {
		return io.MultiReader(bytes.NewReader(b.content[:1<<19]), brokenOff{})
	}
	if _, content, err := b.get("", nil); err == nil {
		t.Errorf("%d bytes are taken for the whole file", len(content))
	}
	until.True(t, "no ticket is left", func() bool {
		b.service.tickets.mutex.Lock()
		defer b.service.tickets.mutex.Unlock()
		return len(b.service.tickets.open) == 0
	})
}

func TestADeviceHasOnlySoManyOpenFiles(t *testing.T) {
	t.Parallel()
	b := newContentBench(t, "a", []byte("content"))
	for range mostOfOneDevice {
		if _, _, err := b.service.tickets.issue("n7", 7); err != nil {
			t.Fatal(err)
		}
	}
	if answer, content, _ := b.get("", nil); answer.StatusCode != http.StatusConflict || !bytes.Contains(content, []byte("explorer:busy")) {
		t.Errorf("one more is %d %s", answer.StatusCode, content)
	}
	if _, _, err := b.service.tickets.issue("n8", 7); err != nil {
		t.Errorf("another device hears %v", err)
	}
}
