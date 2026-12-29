package hub

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheOpenSocketsOfALostPhoneEnd(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, pool, slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	address := strings.Replace(server.URL, "http", "ws", 1) + "/api/v1/"
	open := map[string]*websocket.Conn{}
	for _, path := range []string{"events", "nodes/link"} {
		connection, _, err := websocket.Dial(t.Context(), address+path, nil)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		defer func() { _ = connection.CloseNow() }()
		open[path] = connection
	}
	const lost = `INSERT INTO devices (id, name, hostname, os, owner_login, addresses, tags, online, first_synced_at, synced_at, access_taken_at)
		VALUES ('nDEVELOPER', 'phone', 'phone', 'android', '', '{}', '{}', true, now(), now(), now())`
	if _, err := pool.Exec(t.Context(), lost); err != nil {
		t.Fatal(err)
	}
	if err := running.devices.LoadAccess(t.Context()); err != nil {
		t.Fatal(err)
	}
	limited, cancel := context.WithTimeout(t.Context(), until.Patience())
	defer cancel()
	for path, connection := range open {
		var err error
		for err == nil {
			_, _, err = connection.Read(limited)
		}
		if limited.Err() != nil {
			t.Fatalf("%s stayed open", path)
		}
		_, refused, err := websocket.Dial(t.Context(), address+path, nil)
		if err == nil || refused == nil || refused.StatusCode != http.StatusForbidden {
			t.Fatalf("%s opened again: %v", path, err)
		}
	}
}
