package settings

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func TestSettings(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)

	response := api.Get("/settings")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[Settings](t, response.Body.Bytes()); !got.AlertsEnabled || !got.WakeEnabled {
		t.Fatalf("unexpected defaults %+v", got)
	}

	response = api.Patch("/settings", map[string]any{"wakeEnabled": false})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[Settings](t, response.Body.Bytes()); !got.AlertsEnabled || got.WakeEnabled {
		t.Fatalf("unexpected settings %+v", got)
	}
	if !slices.Contains(fixture.Events.Published(), events.SettingsUpdated) {
		t.Fatal("the change was not published")
	}

	current, err := service.Current(t.Context())
	if err != nil || current.WakeEnabled {
		t.Fatalf("Current() = %+v, %v", current, err)
	}

	response = api.Patch("/settings", map[string]any{"unknown": true})
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
}
