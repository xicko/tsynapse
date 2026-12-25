package jobs

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestAPromptGoesOutOnceAtItsTime(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(onceAt("2026-07-01T21:51:00Z", newPrompt(nil)))
		hub.wantNext(job, "2026-07-01T21:51:00Z")
		if job.Name != "claude in app" || job.Schedule != "" || job.Parameters.Agent.ApprovalPolicy != "ask" || job.Parameters.Agent.WhenAway != "wait" {
			t.Fatalf("the job is %+v with %+v", job, job.Parameters.Agent)
		}
		hub.sleepUntil("2026-07-01T21:50:59Z")
		hub.wantSent()
		hub.sleepUntil("2026-07-01T21:51:01Z")
		hub.wantSent("check the logs")
		if run := hub.wantRun(job.ID, "running", ""); run.SessionID != newSession {
			t.Fatalf("the run belongs to session %q", run.SessionID)
		}
		hub.agents.finish()
		hub.sleep(time.Minute)
		hub.wantRun(job.ID, "succeeded", "")
		done := hub.wantOver(job.ID, "done", 1)
		if done.NextRunAt != nil || done.Parameters.Agent.Text != "" {
			t.Fatalf("a prompt that went out is still kept: %+v", done.Parameters.Agent)
		}
		hub.pass(48 * time.Hour)
		hub.wantSent("check the logs")
		hub.wantPushes()
		hub.wantRunRefused(job.ID, http.StatusConflict)
	})
}

func TestAPromptGoesOutOnceThoughTheHubStartsAgain(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(nil)))
		hub.restart(30 * time.Minute)
		hub.wantSent()
		hub.restart(45 * time.Minute)
		hub.wantSent("check the logs")
		hub.restart(time.Minute)
		hub.wantRun(job.ID, "running", "")
		hub.agents.finish()
		hub.restart(time.Minute)
		hub.wantRun(job.ID, "succeeded", "")
		hub.wantSent("check the logs")
		hub.wantOver(job.ID, "done", 1)
	})
}

func TestAPromptThatIsWrittenDownIsSentAfterARestart(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.failure = errNoWay })
		job := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(nil)))
		hub.sleepUntil("2026-07-01T21:00:05Z")
		first := hub.wantRun(job.ID, "running", "")
		hub.stop()
		hub.agents.set(func() { hub.agents.failure = nil })
		hub.start()
		hub.sleep(time.Second)
		hub.wantSent("check the logs")
		if second := hub.wantRun(job.ID, "running", ""); second.ID != first.ID || hub.agents.sent[0].RunID.String() != first.ID {
			t.Fatalf("the prompt went out for run %s, the first was %s", hub.agents.sent[0].RunID, first.ID)
		}
	})
}

func TestAPromptWaitsForItsComputer(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.away = true })
		job := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(map[string]any{"waitHours": 2})))
		late := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(map[string]any{"waitHours": 1})))
		hub.sleepUntil("2026-07-01T21:59:00Z")
		hub.wantRun(job.ID, "running", "the computer is not connected")
		hub.sleepUntil("2026-07-01T22:01:00Z")
		hub.wantRun(late.ID, "skipped", "the computer is not connected")
		hub.wantOver(late.ID, "done", 0)
		hub.wantPushes("claude in app: The prompt was not sent, because the computer is not connected")
		hub.agents.set(func() { hub.agents.away = false })
		hub.sleep(time.Minute)
		hub.wantSent("check the logs")
		if kept := hub.read(late.ID); kept.Parameters.Agent.Text != "check the logs" {
			t.Fatal("a prompt that did not go out is lost")
		}
	})
}

func TestTheAgentsSayWhenAPromptMoved(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.away = true })
		job := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(nil)))
		hub.sleepUntil("2026-07-01T21:01:00Z")
		hub.wantRun(job.ID, "running", "the computer is not connected")
		hub.agents.set(func() { hub.agents.away = false })
		hub.agents.moved <- struct{}{}
		hub.sleep(time.Second)
		hub.wantSent("check the logs")
		hub.agents.finish()
		hub.agents.moved <- struct{}{}
		hub.sleep(time.Second)
		hub.wantRun(job.ID, "succeeded", "")
	})
}

func TestAPromptIsSkippedWhileItsComputerIsOff(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.away = true })
		job := hub.create(often("0 21 * * *", newPrompt(map[string]any{"whenAway": "skip"}), nil))
		hub.sleepUntil("2026-07-01T21:06:00Z")
		hub.wantRun(job.ID, "skipped", "the computer is not connected")
		hub.agents.set(func() { hub.agents.away = false })
		hub.sleep(time.Hour)
		hub.wantSent()
		hub.wantNext(hub.wantOver(job.ID, "", 0), "2026-07-02T21:00:00Z")
		hub.sleepUntil("2026-07-02T21:00:01Z")
		hub.wantSent("check the logs")
		hub.wantPushes()
	})
}

func TestAMissedTimeIsMadeUpForOnce(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		waits := hub.create(often("0 21 * * *", newPrompt(nil), nil))
		skips := hub.create(often("0 21 * * *", newPrompt(map[string]any{"whenAway": "skip", "text": "never late"}), nil))
		hub.restart(3*24*time.Hour + 3*time.Hour)
		hub.sleep(time.Minute)
		hub.wantSent("check the logs")
		hub.wantRun(waits.ID, "running", "")
		hub.wantRun(skips.ID, "skipped", "the hub was off at that time")
		hub.wantNext(hub.read(waits.ID), "2026-07-05T21:00:00Z")
		hub.agents.finish()
		hub.sleep(time.Minute)
		hub.restart(35 * time.Hour)
		hub.sleep(time.Minute)
		hub.wantSent("check the logs")
		hub.wantRun(waits.ID, "skipped", "the hub was off at that time")
		if runs := hub.runs(waits.ID); len(runs) != 2 {
			t.Fatalf("%d runs after two times without a hub", len(runs))
		}
		hub.wantNext(hub.read(waits.ID), "2026-07-06T21:00:00Z")
	})
}

func TestAPromptDoesNotRunBesideItself(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("0 * * * *", sessionPrompt(), nil))
		hub.sleepUntil("2026-07-01T23:30:00Z")
		hub.wantSent("go on")
		if runs := hub.runs(job.ID); len(runs) != 1 || runs[0].SessionID != knownSession {
			t.Fatalf("the runs are %+v", runs)
		}
		hub.wantRunRefused(job.ID, http.StatusConflict)
		hub.agents.finish()
		hub.sleepUntil("2026-07-02T00:00:01Z")
		hub.wantSent("go on", "go on")
	})
}

func TestAPromptWaitsForAFreeFolder(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.busy = true })
		job := hub.create(often("0 21 * * *", newPrompt(map[string]any{"whenAway": "skip"}), nil))
		hub.sleepUntil("2026-07-01T23:00:00Z")
		hub.wantRun(job.ID, "running", "another agent works in this folder")
		hub.agents.set(func() { hub.agents.busy = false })
		hub.sleep(time.Minute)
		hub.wantSent("check the logs")
	})
}

func TestASwitchedOffOrDeletedPromptStopsWaiting(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.away = true })
		off := hub.create(often("0 21 * * *", newPrompt(nil), nil))
		deleted := hub.create(often("0 21 * * *", newPrompt(nil), nil))
		hub.sleepUntil("2026-07-01T21:30:00Z")
		hub.change(off.ID, map[string]any{"enabled": false})
		hub.sleep(time.Second)
		hub.wantRun(off.ID, "skipped", "its schedule was turned off")
		hub.remove(deleted.ID)
		hub.agents.set(func() { hub.agents.away = false })
		hub.pass(48 * time.Hour)
		hub.wantSent()
		if len(hub.agents.calledOff) != 2 {
			t.Fatalf("called off because %q", hub.agents.calledOff)
		}
	})
}

func TestAPromptCanGoOutBeforeItsTime(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(onceAt("2026-07-02T07:00:00Z", newPrompt(nil)))
		hub.runNow(job.ID)
		hub.sleep(time.Second)
		hub.wantSent("check the logs")
		hub.agents.finish()
		hub.sleepUntil("2026-07-02T08:00:00Z")
		hub.wantSent("check the logs")
		hub.wantOver(job.ID, "done", 1)
	})
}

func TestTheTimeFollowsTheZone(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		body := often("0 7 * * *", newPrompt(nil), nil)
		body["timeZone"] = "Europe/London"
		job := hub.create(body)
		hub.wantNext(job, "2026-07-02T06:00:00Z")
		hub.wantNext(hub.change(job.ID, map[string]any{"timeZone": "Asia/Tokyo"}), "2026-07-01T22:00:00Z")
		hub.wantNext(hub.change(job.ID, map[string]any{"runAt": "2026-07-03T10:00:00+02:00"}), "2026-07-03T08:00:00Z")
		again := hub.change(job.ID, map[string]any{"schedule": "0 9 * * *"})
		hub.wantNext(again, "2026-07-02T00:00:00Z")
		if again.RunAt != nil {
			t.Fatalf("the job has a schedule and the time %s", again.RunAt)
		}
	})
}

func TestAPromptThatCannotBeIsRefused(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.wantRefused(onceAt("2026-07-01T19:00:00Z", newPrompt(nil)), "body.runAt")
		hub.wantRefused(onceAt("2026-07-01T21:00:00Z", newPrompt(map[string]any{"text": " "})), "body.parameters.agent.text")
		hub.wantRefused(onceAt("2026-07-01T21:00:00Z", newPrompt(map[string]any{"sessionId": knownSession})), "body.parameters.agent.sessionId")
		hub.wantRefused(onceAt("2026-07-01T21:00:00Z", map[string]any{"text": "go on", "sessionId": newSession}), "body.parameters.agent.sessionId")
		hub.wantRefused(often("0 21 * * *", newPrompt(nil), map[string]any{"endsAt": "2026-07-01T20:30:00Z"}), "body.limits.endsAt")
		both := onceAt("2026-07-01T21:00:00Z", newPrompt(nil))
		both["schedule"] = "0 21 * * *"
		hub.wantRefused(both, "body.runAt")
		foreign := reminder("Tea", "0 21 * * *")
		foreign["runAt"] = "2026-07-01T21:00:00Z"
		hub.wantRefused(foreign, "body.runAt")
		foreign = reminder("Tea", "0 21 * * *")
		foreign["limits"] = map[string]any{"mostRuns": 2}
		hub.wantRefused(foreign, "body.limits")
		coretest.WantStatus(t, hub.api.Post("/jobs", map[string]any{"kind": "reminder", "schedule": "0 21 * * *", "parameters": map[string]any{"message": "Tea"}}).Code, http.StatusUnprocessableEntity)
	})
}

func TestPromptsWithOneNameAndALongOne(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		first := onceAt("2026-07-01T21:00:00Z", newPrompt(nil))
		first["name"] = "Night"
		hub.create(first)
		hub.create(first)
		hub.create(reminder("Night", "0 21 * * *"))
		if name := shortName(strings.Repeat("ab", nameLimit)); len([]rune(name)) != nameLimit {
			t.Fatalf("a name has %d characters", len([]rune(name)))
		}
	})
}

func TestAPromptThatWentOutLongAgoIsForgotten(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(nil)))
		hub.sleepUntil("2026-07-01T21:00:01Z")
		hub.agents.finish()
		hub.pass(20 * 24 * time.Hour)
		hub.wantOver(job.ID, "done", 1)
		hub.pass(11 * 24 * time.Hour)
		coretest.WantStatus(t, hub.api.Get("/jobs/"+job.ID).Code, http.StatusNotFound)
	})
}

func TestAPromptKeepsThePolicyItWasPlannedWith(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		nightly := func(agent map[string]any) Job { return hub.create(often("0 23 * * *", agent, nil)) }
		standing := func(policy string) { hub.agents.set(func() { hub.agents.standing = policy }) }
		wantPolicy := func(job Job, want string) {
			if got := job.Parameters.Agent.ApprovalPolicy; got != want {
				t.Fatalf("the prompt is planned with %q, want %q", got, want)
			}
		}
		standing("auto")
		job := nightly(newPrompt(nil))
		wantPolicy(job, "auto")
		standing("ask")
		wantPolicy(hub.change(job.ID, map[string]any{"parameters": map[string]any{"agent": newPrompt(map[string]any{"text": "check the disks"})}}), "auto")
		wantPolicy(nightly(newPrompt(nil)), "ask")
		wantPolicy(nightly(newPrompt(map[string]any{"approvalPolicy": "auto"})), "auto")
		wantPolicy(hub.create(onceAt("2026-07-01T22:00:00Z", sessionPrompt())), "")
		hub.sleepUntil("2026-07-01T23:00:01Z")
		for _, sent := range hub.agents.sent {
			if sent.Text == "check the disks" && sent.ApprovalPolicy != "auto" {
				t.Fatalf("the prompt went out with %q", sent.ApprovalPolicy)
			}
		}
		if len(hub.agents.sent) != 4 {
			t.Fatalf("sent %q", hub.agents.texts())
		}
	})
}
