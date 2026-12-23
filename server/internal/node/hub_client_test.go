package node

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
)

func newClient(t *testing.T, settings config.Node) *HubClient {
	t.Helper()
	client, err := NewHubClient(settings)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAnotherComputerIsNeverAskedForNews(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	impostor := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer impostor.Close()
	client := newClient(t, config.Node{HubURL: impostor.URL, HubDevice: "nHUB1CNTRL"})
	if err := client.Read(t.Context(), "/notes", nil, nil); !errors.Is(err, errAnotherDevice) {
		t.Errorf("Read() = %v, want %v", err, errAnotherDevice)
	}
	if _, _, err := client.Events(t.Context()); !errors.Is(err, errAnotherDevice) {
		t.Errorf("Events() = %v, want %v", err, errAnotherDevice)
	}
	if requests.Load() != 0 {
		t.Fatalf("the impostor got %d requests", requests.Load())
	}
}

func TestTheHubAnswersAClient(t *testing.T) {
	t.Parallel()
	var elsewhere atomic.Int32
	routes := http.NewServeMux()
	routes.HandleFunc("/below/api/v1/notes", func(response http.ResponseWriter, request *http.Request) {
		_, _ = io.WriteString(response, `{"items":["`+request.URL.RawQuery+`"]}`)
	})
	routes.HandleFunc("/below/api/v1/broken", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, `{"items":"a private note"}`)
	})
	routes.HandleFunc("/below/api/v1/refused", func(response http.ResponseWriter, _ *http.Request) {
		http.Error(response, "a private reason", http.StatusForbidden)
	})
	routes.Handle("/below/api/v1/moved", http.RedirectHandler("/elsewhere", http.StatusFound))
	routes.HandleFunc("/elsewhere", func(http.ResponseWriter, *http.Request) { elsewhere.Add(1) })
	server := httptest.NewServer(routes)
	defer server.Close()
	client := newClient(t, config.Node{HubURL: server.URL + "/below/"})

	var listed struct{ Items []string }
	if err := client.Read(t.Context(), "/notes", url.Values{"limit": {"100"}}, &listed); err != nil || listed.Items[0] != "limit=100" {
		t.Fatalf("Read() = %v, %v", listed, err)
	}
	for path, refusal := range map[string]string{"/broken": "cannot be read", "/refused": "403", "/moved": "302"} {
		err := client.Read(t.Context(), path, nil, &listed)
		if err == nil || !strings.Contains(err.Error(), refusal) || strings.Contains(err.Error(), "private") {
			t.Errorf("Read(%s) = %v, want %q and nothing private", path, err, refusal)
		}
	}
	if elsewhere.Load() != 0 {
		t.Fatal("the client followed the redirect")
	}
}
