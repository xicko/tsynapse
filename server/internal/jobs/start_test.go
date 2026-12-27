package jobs

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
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

func TestOtherFeaturesHearWhichComputerAJobWakes(t *testing.T) {
	onCommands(t, func(hub *harness) {
		for name, wakes := range map[string]bool{"Woken": true, "Awake": false} {
			body := command(map[string]any{"wake": wakes}, "")
			body["name"] = name
			want := core.ActionTarget{Name: name}
			if wakes {
				want.Wakes = "node-1"
			}
			if target, err := hub.service.Startable(hub.t.Context(), uuid.MustParse(hub.create(body).ID)); err != nil || target != want {
				t.Fatalf("Startable() = %+v, %v, want %+v", target, err, want)
			}
		}
	})
}

func TestOtherFeaturesHearWhyACommandWillNotStart(t *testing.T) {
	onCommands(t, func(hub *harness) {
		made := func(name string, asksFirst bool) uuid.UUID {
			body := command(map[string]any{"asksFirst": asksFirst}, "")
			body["name"] = name
			return uuid.MustParse(hub.create(body).ID)
		}
		free, asking := made("Free", false), made("Asking", true)
		hub.giver.refusal = "only a phone or tablet can allow this"
		waiting := made("Waiting", false)

		person := identity.WithCaller(hub.t.Context(), identity.Caller{Login: "me@example.com"})
		for jobID, want := range map[uuid.UUID]error{asking: errAsksFirst, waiting: errWaitsForYes} {
			for doing, err := range map[string]error{"MayStart": hub.service.MayStart(person, jobID), "Start": hub.service.Start(person, jobID)} {
				var status huma.StatusError
				if !errors.As(err, &status) || status.GetStatus() != http.StatusConflict || err.Error() != want.Error() {
					t.Fatalf("%s() = %v, want %v", doing, err, want)
				}
			}
		}
		hub.wantNothingRun()
		if err := errors.Join(hub.service.MayStart(person, free), hub.service.Start(person, free)); err != nil {
			t.Fatalf("a command that may start gave %v", err)
		}
		if err := hub.service.MayStart(person, uuid.New()); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("looking for an unknown job gave %v", err)
		}
	})
}
