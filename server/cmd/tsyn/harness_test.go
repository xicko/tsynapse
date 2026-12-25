package main

import (
	"context"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hub"
)

const (
	lowestHubPort = 20000
	hubPorts      = 10000
	portTries     = 100
)

func addressNoTestServerGets(t *testing.T) string {
	t.Helper()
	for range portTries {
		address := net.JoinHostPort("127.0.0.1", strconv.Itoa(lowestHubPort+rand.IntN(hubPorts)))
		listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", address)
		if err != nil {
			continue
		}
		if err := listener.Close(); err != nil {
			t.Fatal(err)
		}
		return address
	}
	t.Fatal("no port is free for a hub")
	return ""
}

func hubSettings(t *testing.T, database, files string) config.Hub {
	t.Helper()
	return config.Hub{
		Environment:           config.Development,
		Listen:                addressNoTestServerGets(t),
		DatabaseURL:           database,
		FilesDir:              files,
		TailscaleSocket:       filepath.Join(t.TempDir(), "none"),
		NotificationRetention: time.Hour,
	}
}

const patience = time.Minute

func startHub(t *testing.T, settings config.Hub) (address string, stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() {
		ended <- hub.Start(ctx, settings, slog.New(slog.DiscardHandler))
		close(ended)
	}()
	stop = func() {
		cancel()
		if err := <-ended; err != nil {
			t.Errorf("the hub ended with %v", err)
		}
	}
	t.Cleanup(stop)
	waitUntil(t, "the hub is ready", func() bool { return hub.CheckReady(ctx, settings) == nil })
	return "http://" + settings.Listen, stop
}

func waitUntil(t *testing.T, what string, reached func() bool) {
	t.Helper()
	for deadline := time.Now().Add(patience); !reached(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long until %s", what)
		}
	}
}

func call(t *testing.T, method, url, content string, header map[string]string) []byte {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range header {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode >= http.StatusBadRequest {
		t.Fatalf("%s %s: %s: %s", method, url, response.Status, body)
	}
	return body
}
