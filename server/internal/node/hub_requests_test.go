package node

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
)

const someFile = "0197c0de-0000-7000-8000-000000000001"

func TestTheHubIsAskedUnderItsAddress(t *testing.T) {
	t.Parallel()
	hub := http.NewServeMux()
	hub.HandleFunc("GET /below/api/v1/files/"+someFile+"/content", func(response http.ResponseWriter, request *http.Request) {
		_, _ = fmt.Fprint(response, request.Header.Get("Range"))
	})
	server := httptest.NewServer(hub)
	defer server.Close()
	requests, err := NewHubRequests(config.Node{HubURL: server.URL + "/below/", HubDevice: thisComputer})
	if err != nil {
		t.Fatal(err)
	}
	response, err := requests.FileContent(t.Context(), someFile, 5)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if body, err := io.ReadAll(response.Body); err != nil || string(body) != "bytes=5-" {
		t.Fatalf("the hub answered %q, %v", body, err)
	}
}

func TestAnotherComputerIsNeverAskedForAFile(t *testing.T) {
	t.Parallel()
	var asked atomic.Int32
	impostor := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked.Add(1) }))
	defer impostor.Close()
	requests, err := NewHubRequests(config.Node{HubURL: impostor.URL, HubDevice: "nHUB1CNTRL"})
	if err != nil {
		t.Fatal(err)
	}
	response, err := requests.FileContent(t.Context(), someFile, 0)
	if err == nil {
		_ = response.Body.Close()
	}
	if !errors.Is(err, errAnotherDevice) {
		t.Fatalf("Get() = %v, want %v", err, errAnotherDevice)
	}
	if asked.Load() != 0 {
		t.Fatal("the impostor was asked for the file")
	}
}

func TestOnlyAFileIsAskedFor(t *testing.T) {
	t.Parallel()
	requests, err := NewHubRequests(config.Node{HubURL: "http://hub.test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", "../settings", someFile + "?x"} {
		response, err := requests.FileContent(t.Context(), id, 0)
		if err == nil {
			_ = response.Body.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "id of a file") {
			t.Errorf("the file %q got %v", id, err)
		}
	}
}
