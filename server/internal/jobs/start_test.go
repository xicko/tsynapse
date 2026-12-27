package jobs

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

var home = core.ActionSource{Kind: core.SourceRule, Name: wording.Say("When a message comes, %s", wording.Say("pause all agents"))}

func TestOtherFeaturesStartAJob(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		reminder := uuid.MustParse(hub.create(map[string]any{
			"name": "Water", "kind": "reminder", "schedule": "0 8 * * *", "parameters": map[string]any{"message": "plants"},
		}).ID)
		prompt := uuid.MustParse(hub.create(onceAt("2026-07-01T23:00:00Z", newPrompt(nil))).ID)
		goesOn := uuid.MustParse(hub.create(onceAt("2026-07-01T23:00:00Z", sessionPrompt())).ID)

		for _, want := range []struct {
			jobID    uuid.UUID
			target   core.ActionTarget
			computer string
		}{
			{reminder, core.ActionTarget{Name: wording.AsIs("Water")}, ""},
			{prompt, core.ActionTarget{Name: wording.AsIs("claude in app"), StartsAgent: true}, "node-1"},
			{goesOn, core.ActionTarget{Name: wording.AsIs("Tidy up"), StartsAgent: true}, "node-2"},
		} {
			if target, err := hub.service.Startable(hub.t.Context(), want.jobID); err != nil || target != want.target {
				t.Fatalf("Startable() = %+v, %v, want %+v", target, err, want.target)
			}
			if computer, err := hub.service.Start(hub.t.Context(), want.jobID, home); err != nil || computer != want.computer {
				t.Fatalf("Start(%s) = %q, %v, want %q", want.target.Name, computer, err, want.computer)
			}
			if run := hub.read(want.jobID.String()).LastRun; run.Trigger != "rule" || run.StartedBy != "When a message comes, pause all agents" {
				t.Fatalf("the run of %s says that %q %q started it", want.target.Name, run.Trigger, run.StartedBy)
			}
			shown, err := hub.service.get(hub.t.Context(), &PathInput{JobID: want.jobID.String()})
			if err != nil {
				t.Fatal(err)
			}
			if run, _ := shown.Body.LastRun.ToldIn(wording.Mongolian).(JobRun); run.StartedBy != "Мэдэгдэл ирэхэд бүх агентыг түр зогсоох" {
				t.Fatalf("in Mongolian the run of %s says that %q started it", want.target.Name, run.StartedBy)
			}
		}
		hub.sleep(followPause)
		if sent := hub.agents.texts(); len(sent) != 2 || !slices.Contains(sent, "check the logs") || !slices.Contains(sent, "go on") {
			t.Fatalf("sent %q", sent)
		}

		var status huma.StatusError
		if _, err := hub.service.Start(hub.t.Context(), prompt, home); !errors.As(err, &status) || status.GetStatus() != http.StatusConflict {
			t.Fatalf("starting a running job gave %v", err)
		}
		if _, err := hub.service.Start(hub.t.Context(), uuid.New(), home); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("starting an unknown job gave %v", err)
		}
		if _, err := hub.service.Startable(hub.t.Context(), uuid.New()); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("looking for an unknown job gave %v", err)
		}
	})
}

func TestRunsThatBecomeOneKeepWhoStartedThemInEveryLanguage(t *testing.T) {
	onFakeClock(t, "2026-01-05T00:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Water", "0 0 1 1 *"))
		start := func() {
			if _, err := hub.service.Start(hub.t.Context(), uuid.MustParse(job.ID), home); err != nil {
				t.Fatal(err)
			}
			hub.sleep(time.Second)
		}
		start()
		hub.execute("UPDATE job_runs SET started_by_texts = '{}'")
		for range newestRuns + 1 {
			start()
		}
		runs := coretest.AnswerIn[core.Page[JobRun]](hub.t, "mn", hub.service, http.MethodGet, "/jobs/"+job.ID+"/runs?limit=90", nil).Items
		if oldest := runs[len(runs)-1]; oldest.Count != 2 || oldest.StartedBy != "Мэдэгдэл ирэхэд бүх агентыг түр зогсоох" {
			t.Fatalf("%d runs, and the oldest is %+v", len(runs), oldest)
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
			_, failure := hub.service.Start(person, jobID, home)
			for doing, err := range map[string]error{"MayStart": hub.service.MayStart(person, jobID), "Start": failure} {
				var status huma.StatusError
				if !errors.As(err, &status) || status.GetStatus() != http.StatusConflict || err.Error() != want.Error() {
					t.Fatalf("%s() = %v, want %v", doing, err, want)
				}
			}
		}
		hub.wantNothingRun()
		if err := hub.service.MayStart(person, free); err != nil {
			t.Fatalf("a command that may start gave %v", err)
		}
		if computer, err := hub.service.Start(person, free, home); err != nil || computer != "node-1" {
			t.Fatalf("a command that may start gave %q, %v", computer, err)
		}
		if run := hub.lastRun(free.String()); run.Trigger != "rule" || run.StartedBy != "When a message comes, pause all agents" {
			t.Fatalf("the run of the command says that %q %q started it", run.Trigger, run.StartedBy)
		}
		if err := hub.service.MayStart(person, uuid.New()); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("looking for an unknown job gave %v", err)
		}
	})
}
