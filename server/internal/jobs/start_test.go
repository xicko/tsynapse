package jobs

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestOtherFeaturesStartAJob(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		reminder := uuid.MustParse(hub.create(map[string]any{
			"name": "Water", "kind": "reminder", "schedule": "0 8 * * *", "parameters": map[string]any{"message": "plants"},
		}).ID)
		prompt := uuid.MustParse(hub.create(onceAt("2026-07-01T23:00:00Z", newPrompt(nil))).ID)

		for jobID, want := range map[uuid.UUID]core.ActionTarget{
			reminder: {Name: "Water"},
			prompt:   {Name: "claude in app", StartsAgent: true},
		} {
			if target, err := hub.service.Startable(hub.t.Context(), jobID); err != nil || target != want {
				t.Fatalf("Startable() = %+v, %v, want %+v", target, err, want)
			}
			if err := hub.service.Start(hub.t.Context(), jobID); err != nil {
				t.Fatalf("Start(%s) = %v", want.Name, err)
			}
		}
		hub.sleep(followPause)
		hub.wantSent("check the logs")

		var status huma.StatusError
		if err := hub.service.Start(hub.t.Context(), prompt); !errors.As(err, &status) || status.GetStatus() != http.StatusConflict {
			t.Fatalf("starting a running job gave %v", err)
		}
		if err := hub.service.Start(hub.t.Context(), uuid.New()); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("starting an unknown job gave %v", err)
		}
		if _, err := hub.service.Startable(hub.t.Context(), uuid.New()); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("looking for an unknown job gave %v", err)
		}
	})
}
