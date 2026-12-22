package push

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestNothingIsSentWithoutAProvider(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config = config.Hub{}
	api := coretest.Serve(t, running.Service, coretest.Caller)

	response := api.Post("/broadcasts", map[string]any{"title": "Hello", "body": "World"})
	coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
	for range queueSize + 1 {
		running.push(t, core.Message{Title: "Hello"})
	}
	if len(running.queue) != 0 {
		t.Fatalf("%d messages wait for nobody", len(running.queue))
	}
	if err := running.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if logged := running.logs.String(); logged != "" {
		t.Fatalf("logged %s", logged)
	}
}

func TestBroadcastReachesEveryDeviceAndNtfy(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.register(t, map[string]string{"n1": "laptop", "n2": "phone"})
	running.start(t)
	api := coretest.Serve(t, running.Service, coretest.Caller)

	response := api.Post("/broadcasts", map[string]any{"title": "Dinner", "body": "Now", "urgent": true})
	coretest.WantStatus(t, response.Code, http.StatusAccepted)
	coretest.WantStatus(t, api.Post("/broadcasts", map[string]any{"title": "", "body": "Now"}).Code, http.StatusUnprocessableEntity)
	running.finish(t)

	wantTokens(t, running.fcm.tokens(), "laptop", "phone")
	for _, sent := range running.fcm.sent() {
		if sent.Data[categoryKey] != broadcastCategory || sent.Notification != (fcmNotification{Title: "Dinner", Body: "Now"}) {
			t.Fatalf("sent %+v", sent)
		}
	}
	if sent := running.ntfy.sent(); len(sent) != 1 || sent[0].Title != "Dinner" || sent[0].Message != "Now" {
		t.Fatalf("ntfy got %+v", sent)
	}
	response = api.Post("/broadcasts", map[string]any{"title": "Late", "body": "Stopped"})
	coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
}

func TestAFullQueueRefusesInsteadOfBlocking(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	api := coretest.Serve(t, running.Service, coretest.Caller)
	for range queueSize {
		running.push(t, core.Message{Title: "Waiting"})
	}
	if err := running.Send(t.Context(), core.Message{}); err == nil {
		t.Fatal("a full queue took another message")
	}
	response := api.Post("/broadcasts", map[string]any{"title": "Hello", "body": "World"})
	coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
}
