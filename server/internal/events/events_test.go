package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestSocketDeliversEvents(t *testing.T) {
	hub := NewHub("1.2.3", slog.New(slog.DiscardHandler))
	server := httptest.NewServer(hub)
	defer server.Close()

	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.CloseNow() }()

	first := read(t, connection)
	if hello, _ := first.Data.(map[string]any); first.Type != Ready || hello["release"] != "1.2.3" {
		t.Fatalf("first event = %+v, want %s with the release", first, Ready)
	}
	hub.Publish(DeviceUpdated, DeviceData{DeviceID: "n1"})
	got := read(t, connection)
	data, _ := got.Data.(map[string]any)
	if got.Type != DeviceUpdated || data["deviceId"] != "n1" || got.ID == "" {
		t.Fatalf("unexpected event %+v", got)
	}
}

func TestAQuietSocketHearsAHeartbeat(t *testing.T) {
	hub := NewHub("1.2.3", slog.New(slog.DiscardHandler))
	hub.heartbeatEvery = 20 * time.Millisecond
	server := httptest.NewServer(hub)
	defer server.Close()

	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.CloseNow() }()

	if got := read(t, connection); got.Type != Ready {
		t.Fatalf("event = %+v, want %s", got, Ready)
	}
	for range 3 {
		if got := read(t, connection); got.Type != Heartbeat || got.Data != nil {
			t.Fatalf("event = %+v, want %s without data", got, Heartbeat)
		}
	}
}

func TestAClientChoosesHowOftenItHearsFromTheHub(t *testing.T) {
	hub := NewHub("1.2.3", slog.New(slog.DiscardHandler))
	hub.UseHubID(func(context.Context) (string, error) { return "hub-1", nil })
	server := httptest.NewServer(hub)
	defer server.Close()
	for query, want := range map[string]float64{"": 30, "?heartbeat=12": 12, "?heartbeat=1": 5, "?heartbeat=90": 30, "?heartbeat=-1": 5, "?heartbeat=soon": 30} {
		connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1)+query, nil)
		if err != nil {
			t.Fatal(err)
		}
		hello, _ := read(t, connection).Data.(map[string]any)
		_ = connection.CloseNow()
		if hello["heartbeatSeconds"] != want || hello["hubId"] != "hub-1" {
			t.Errorf("%q is greeted with %v, want %v seconds and the id of the hub", query, hello, want)
		}
	}
}

func TestSlowSubscriberIsDropped(t *testing.T) {
	hub := NewHub("1.2.3", slog.New(slog.DiscardHandler))
	subscription := hub.Subscribe()
	for range subscriberBuffer + 1 {
		hub.Publish(DevicesSynced, nil)
	}
	received := 0
	for range subscription.Messages() {
		received++
	}
	if received != subscriberBuffer {
		t.Fatalf("received %d events, want %d", received, subscriberBuffer)
	}
	hub.Unsubscribe(subscription)
}

func read(t *testing.T, connection *websocket.Conn) Event {
	t.Helper()
	_, message, err := connection.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var event Event
	if err := json.Unmarshal(message, &event); err != nil {
		t.Fatal(err)
	}
	return event
}
