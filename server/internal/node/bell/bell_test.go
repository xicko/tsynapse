package bell

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/until"
)

type house struct {
	work  []node.Work
	by    node.Asker
	slept chan struct{}
	woke  chan struct{}
}

func (h *house) Work(by node.Asker) []node.Work {
	h.by = by
	return h.work
}

func (h *house) RestWhile(connected context.Context, _ node.Asker) []node.Work {
	if len(h.work) > 0 {
		return h.work
	}
	context.AfterFunc(connected, func() { close(h.woke) })
	close(h.slept)
	return nil
}

func hung(t *testing.T, work ...node.Work) (folder string, asked *house, found *Bell) {
	t.Helper()
	folder = t.TempDir()
	asked = &house{work: work, slept: make(chan struct{}), woke: make(chan struct{})}
	remove, err := Hang(folder, asked, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(remove)
	found, err = Find(folder)
	if err != nil {
		t.Fatal(err)
	}
	return folder, asked, found
}

func TestANodeSaysWhatItDoes(t *testing.T) {
	folder, asked, found := hung(t, node.Work{What: "an agent at work in shop"}, node.Work{What: "this one", Own: true})
	by := node.Asker{Agent: "session", InTerminal: true}
	work, err := found.Work(t.Context(), by)
	if err != nil || !slices.Equal(work, asked.work) || asked.by != by {
		t.Fatalf("the node said %+v to %+v: %v", work, asked.by, err)
	}
	if work, wake, err := found.Rest(t.Context(), by); err != nil || wake != nil || len(work) != 2 {
		t.Fatalf("a node at work rests: %+v, %v", work, err)
	}
	if about, err := os.Stat(filepath.Join(folder, fileName)); err != nil || runtime.GOOS != "windows" && about.Mode().Perm() != 0o600 {
		t.Fatalf("others can read how to ask: %v, %v", about, err)
	}
}

func TestANodeRestsOnlyWhileSomebodyHoldsTheBell(t *testing.T) {
	for name, let := range map[string]func(wake, stop func()){
		"let go":        func(wake, _ func()) { wake() },
		"gone in haste": func(_, stop func()) { stop() },
	} {
		t.Run(name, func(t *testing.T) {
			_, asked, found := hung(t)
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			work, wake, err := found.Rest(ctx, node.Asker{})
			if err != nil || len(work) != 0 {
				t.Fatalf("a node without work does not rest: %+v, %v", work, err)
			}
			until.Received(t, asked.slept)
			select {
			case <-asked.woke:
				t.Fatal("the node woke while the bell was held")
			case <-time.After(50 * time.Millisecond):
			}
			let(wake, stop)
			select {
			case <-asked.woke:
			case <-time.After(until.Patience()):
				t.Fatal("the node sleeps on")
			}
		})
	}
}

func TestNobodyAnswersWhereNoNodeRuns(t *testing.T) {
	if _, err := Find(t.TempDir()); !errors.Is(err, ErrNobody) {
		t.Fatalf("Find() = %v in an empty folder", err)
	}
	folder, _, found := hung(t)
	stranger := &Bell{Address: found.Address, Token: "guessed"}
	if _, err := stranger.Work(t.Context(), node.Asker{}); !errors.Is(err, ErrNobody) {
		t.Fatalf("a stranger is answered: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(folder, fileName))
	if err != nil {
		t.Fatal(err)
	}
	remove, err := Hang(folder, &house{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	remove()
	if err := os.WriteFile(filepath.Join(folder, fileName), []byte(`{"address":"http://127.0.0.1:1/work","token":"old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	crashed, err := Find(folder)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := crashed.Work(t.Context(), node.Asker{}); !errors.Is(err, ErrNobody) {
		t.Fatalf("a node that crashed answers: %v, after %s", err, content)
	}
}

func TestOnlyWhoReadsTheTokenHearsWhatTheNodeDoes(t *testing.T) {
	folder, asked, found := hung(t, node.Work{What: "an agent at work in shop"})
	if details, err := os.Stat(filepath.Join(folder, fileName)); err != nil || runtime.GOOS != "windows" && details.Mode().Perm() != 0o600 {
		t.Fatalf("the token lies in a file with the rights %v, %v", details.Mode(), err)
	}
	client := &http.Client{Timeout: patience}
	for name, change := range map[string]func(*http.Request){
		"no token":    func(request *http.Request) { request.Header.Del("Authorization") },
		"wrong token": func(request *http.Request) { request.Header.Set("Authorization", "Bearer nope") },
		"a browser":   func(request *http.Request) { request.Header.Set("Origin", "https://example.com") },
	} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, found.Address, strings.NewReader(`{"agent":"session"}`))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Authorization", "Bearer "+found.Token)
		change(request)
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusForbidden || asked.by.Agent != "" {
			t.Errorf("%s: status = %d, and the node heard %+v", name, response.StatusCode, asked.by)
		}
	}
}

type appBeside struct{}

func (appBeside) ServeHTTP(response http.ResponseWriter, _ *http.Request) {
	response.WriteHeader(http.StatusTeapot)
}

func (appBeside) Key() string { return "the key of the cameras" }

func TestTheAppFindsWhereItsCamerasGo(t *testing.T) {
	folder := t.TempDir()
	remove, err := Hang(folder, &house{}, appBeside{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(remove)
	found, err := Find(folder)
	if err != nil || found.CamerasKey != (appBeside{}).Key() {
		t.Fatalf("the app reads the key %q, %v", found.CamerasKey, err)
	}
	for name, test := range map[string]struct {
		change func(*http.Request)
		want   int
	}{
		"the app":      {func(*http.Request) {}, http.StatusTeapot},
		"a browser":    {func(request *http.Request) { request.Header.Set("Origin", "https://example.com") }, http.StatusForbidden},
		"another name": {func(request *http.Request) { request.Host = "example.com" }, http.StatusForbidden},
	} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, strings.Replace(found.Cameras, "ws://", "http://", 1), nil)
		if err != nil {
			t.Fatal(err)
		}
		test.change(request)
		response, err := (&http.Client{Timeout: time.Minute}).Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != test.want {
			t.Errorf("%s gets %d, want %d", name, response.StatusCode, test.want)
		}
	}
	if _, _, plain := hung(t); plain.Cameras != "" || plain.CamerasKey != "" {
		t.Error("a node without an app names a page for cameras")
	}
}
