package node

import (
	"compress/gzip"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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

type rawHub struct {
	address string
	callers atomic.Int32
}

func answerWith(t *testing.T, answer string) *rawHub {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	hub := &rawHub{address: "http://" + listener.Addr().String()}
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			hub.callers.Add(1)
			t.Cleanup(func() { _ = connection.Close() })
			go func() {
				request := make([]byte, 4<<10)
				for {
					if _, err := connection.Read(request); err != nil {
						return
					}
					_, _ = io.WriteString(connection, answer)
				}
			}()
		}
	}()
	return hub
}

func TestWhatFollowsAnAnswerReachesNoLog(t *testing.T) {
	var logged strings.Builder
	before := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(before)
	const answer = "HTTP/1.1 200 OK\r\nContent-Length: 12\r\n\r\n" + `{"items":[]}` + `{"body":"a private note"}`
	hub := answerWith(t, answer)
	client := newClient(t, config.Node{HubURL: hub.address})
	for range 3 {
		var listed struct{ Items []string }
		if err := client.Read(t.Context(), "/notes", nil, &listed); err != nil {
			t.Fatalf("Read() = %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if hub.callers.Load() != 3 {
		t.Errorf("3 answers came over %d connections", hub.callers.Load())
	}
	if logged.Len() != 0 {
		t.Errorf("logged %s", logged.String())
	}
}

func TestAPathThatTheHubDoesNotKnowIsItsOwnError(t *testing.T) {
	t.Parallel()
	for status, unknown := range map[string]bool{"404 Not Found": true, "503 Service Unavailable": false} {
		client := newClient(t, config.Node{HubURL: answerWith(t, "HTTP/1.1 "+status+"\r\nContent-Length: 0\r\n\r\n").address})
		err := client.Read(t.Context(), "/file-arrivals", nil, &struct{}{})
		if err == nil || errors.Is(err, ErrUnknownPath) != unknown {
			t.Fatalf("Read() = %v after %s", err, status)
		}
	}
}

func TestAnErrorNamesNothingThatTheHubWrote(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]string{
		"no HTTP":             `{"body":"a private note"}` + "\r\n\r\n",
		"a header of its own": "HTTP/1.1 200 OK\r\na private note\r\n\r\n",
		"a status of its own": "HTTP/1.1 403 a private note\r\nContent-Length: 0\r\n\r\n",
		"a number of its own": "HTTP/1.1 200 OK\r\nContent-Length: a private note\r\n\r\n",
		"a cut answer":        "HTTP/1.1 200 OK\r\nContent-Length: 14\r\n\r\na private note",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client := newClient(t, config.Node{HubURL: answerWith(t, answer).address})
			err := client.Read(t.Context(), "/notes", nil, &struct{}{})
			if err == nil || !strings.Contains(err.Error(), "/notes") || strings.Contains(err.Error(), "private") {
				t.Fatalf("Read() = %v", err)
			}
		})
	}
}

func TestAnAnswerIsNeverTooLongAlsoWhenItCameSmall(t *testing.T) {
	t.Parallel()
	routes := http.NewServeMux()
	pack := func(path, content string) {
		routes.HandleFunc(path, func(response http.ResponseWriter, request *http.Request) {
			if request.Header.Get("Accept-Encoding") != "gzip" {
				t.Errorf("%s was asked for with the encoding %q", path, request.Header.Get("Accept-Encoding"))
			}
			response.Header().Set("Content-Encoding", "gzip")
			packed := gzip.NewWriter(response)
			_, _ = io.WriteString(packed, content)
			_ = packed.Close()
		})
	}
	pack("/api/v1/packed", `{"items":["one"]}`)
	pack("/api/v1/bomb", `{"items":["`+strings.Repeat("a", largestAnswer)+`"]}`)
	routes.HandleFunc("/api/v1/torn", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Encoding", "gzip")
		_, _ = io.WriteString(response, "a private note")
	})
	routes.HandleFunc("/api/v1/long", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, `{"items":["`+strings.Repeat("a", largestAnswer)+`"]}`)
	})
	routes.HandleFunc("/api/v1/large", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, `{"items":["`+strings.Repeat("a", largestAnswer-len(`{"items":[""]}`))+`"]}`)
	})
	server := httptest.NewServer(routes)
	defer server.Close()
	client := newClient(t, config.Node{HubURL: server.URL})
	var listed struct{ Items []string }
	if err := client.Read(t.Context(), "/packed", nil, &listed); err != nil || !slices.Equal(listed.Items, []string{"one"}) {
		t.Errorf("Read(/packed) = %v, %v", listed, err)
	}
	for _, path := range []string{"/long", "/bomb", "/torn"} {
		if err := client.Read(t.Context(), path, nil, &listed); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("Read(%s) = %v", path, err)
		}
	}
	if err := client.Read(t.Context(), "/large", nil, &listed); err != nil {
		t.Errorf("Read(/large) = %v", err)
	}
}
