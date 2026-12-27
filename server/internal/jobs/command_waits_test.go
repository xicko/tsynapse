package jobs

import (
	"maps"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type linksStandIn struct {
	core.Nodes
	mutex  sync.Mutex
	linked []string
}

func (l *linksStandIn) NodeIDs() []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.linked
}

func (l *linksStandIn) WithCapability(nodelink.Capability) []string {
	return l.NodeIDs()
}

func (h *harness) goesAway() {
	h.t.Helper()
	h.shell.isAway(true)
	h.links.mutex.Lock()
	defer h.links.mutex.Unlock()
	h.links.linked = nil
}

func (h *harness) comesBack() {
	h.t.Helper()
	h.shell.isAway(false)
	h.links.mutex.Lock()
	h.links.linked = []string{"node-1"}
	h.links.mutex.Unlock()
	h.service.NodeChanged(h.t.Context(), "node-1", []nodelink.Capability{nodelink.CapabilityTerminal})
	h.sleep(time.Second)
}

func (h *harness) wantRanOnce(jobID, runID string) {
	h.t.Helper()
	if run := h.lastRun(jobID); run.ID != runID || run.Status != "succeeded" || !run.Waited || run.WaitUntil != nil || run.AsksSince != nil {
		h.t.Fatalf("the run is %+v", run)
	}
	if asked := h.shell.taken(); len(asked) != 1 {
		h.t.Fatalf("the computer was asked %d times", len(asked))
	}
}

func (h *harness) wantEnded(jobID, status, message string) {
	h.t.Helper()
	if run := h.lastRun(jobID); run.Status != status || run.Message != message || run.WaitUntil != nil {
		h.t.Fatalf("the run is %+v, want %s: %s", run, status, message)
	}
	h.shell.taken()
	h.comesBack()
	h.wantNothingRun()
}

func waiting(more map[string]any, schedule string) map[string]any {
	wanted := map[string]any{"waitHours": 12}
	maps.Copy(wanted, more)
	return command(wanted, schedule)
}

func (h *harness) pressWhileAway(body map[string]any) (jobID, runID string) {
	h.t.Helper()
	h.goesAway()
	job := h.create(body)
	response := h.api.Post("/jobs/"+job.ID+"/runs", map[string]any{"confirmed": true})
	coretest.WantStatus(h.t, response.Code, http.StatusAccepted)
	run := h.lastRun(job.ID)
	if run.Status != "running" || run.WaitUntil == nil || run.WaitUntil.Sub(run.StartedAt) != 12*time.Hour || run.Message != "desk is not connected" {
		h.t.Fatalf("the run is %+v", run)
	}
	h.shell.taken()
	return job.ID, run.ID
}

func TestACommandWaitsForItsComputerAndRunsOnce(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, runID := hub.pressWhileAway(waiting(nil, ""))
		hub.wantPushes("Restart the shop: desk is offline. It runs when it is back")
		if again := hub.runNow(jobID); again.ID != runID {
			t.Fatalf("a second press made another run: %+v", again)
		}
		hub.sleep(3 * time.Hour)
		hub.wantNothingRun()
		hub.wantPushes()
		hub.comesBack()
		hub.comesBack()
		hub.wantRanOnce(jobID, runID)
		hub.wantPushes("Restart the shop: Done on desk")
		hub.sleep(24 * time.Hour)
		hub.comesBack()
		hub.wantNothingRun()
	})
}

func TestAPressAndAReturnAtOnceRunACommandOnce(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, runID := hub.pressWhileAway(waiting(nil, ""))
		hub.shell.work("", time.Minute)
		hub.shell.isAway(false)
		hub.links.mutex.Lock()
		hub.links.linked = []string{"node-1"}
		hub.links.mutex.Unlock()
		var pressed sync.WaitGroup
		for range 3 {
			hub.service.NodeChanged(t.Context(), "node-1", []nodelink.Capability{nodelink.CapabilityTerminal})
			pressed.Go(func() { hub.api.Post("/jobs/" + jobID + "/runs") })
		}
		pressed.Wait()
		hub.sleep(2 * time.Minute)
		hub.wantRanOnce(jobID, runID)
	})
}

func TestACommandThatBrokeOffLateIsNotRepeated(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.pressWhileAway(waiting(nil, ""))
		hub.shell.will(nodelink.TerminalRan{}, errBroke)
		hub.comesBack()
		if asked := hub.shell.taken(); len(asked) != 1 {
			t.Fatalf("the computer was asked %d times", len(asked))
		}
		hub.wantEnded(jobID, "failed", "the connection to desk broke, and with it the command ended")
	})
}

func TestACommandWaitsOnWhenTheLinkBreaksBeforeItIsSent(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, runID := hub.pressWhileAway(waiting(nil, ""))
		hub.push.take()
		hub.shell.isAway(true)
		hub.links.mutex.Lock()
		hub.links.linked = []string{"node-1"}
		hub.links.mutex.Unlock()
		hub.service.NodeChanged(t.Context(), "node-1", []nodelink.Capability{nodelink.CapabilityTerminal})
		hub.sleep(time.Minute)
		if run := hub.lastRun(jobID); run.Status != "running" || run.WaitUntil == nil {
			t.Fatalf("the run is %+v", run)
		}
		if asked := hub.shell.taken(); len(asked) == 0 || len(asked) > 30 {
			t.Fatalf("the computer was asked %d times", len(asked))
		}
		hub.wantPushes()
		hub.comesBack()
		hub.wantRanOnce(jobID, runID)
	})
}

func TestACommandWaitsThroughARestartOfTheHub(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, runID := hub.pressWhileAway(waiting(nil, ""))
		hub.stop()
		hub.start()
		hub.comesBack()
		hub.wantRanOnce(jobID, runID)
	})
}

func TestACommandWaitsAlsoWhenTheHubStopsWhileItWakesTheComputer(t *testing.T) {
	onCommands(t, func(hub *harness) {
		hub.goesAway()
		job := hub.create(waiting(map[string]any{"wake": true}, ""))
		run := hub.runNow(job.ID)
		hub.sleep(10 * time.Second)
		hub.stop()
		hub.start()
		hub.shell.taken()
		hub.comesBack()
		hub.wantRanOnce(job.ID, run.ID)
	})
}

func TestARestoredBackupRepeatsNoCommand(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.pressWhileAway(waiting(nil, ""))
		hub.stop()
		hub.execute("UPDATE job_runs SET waits_in = 1")
		hub.start()
		hub.wantEnded(jobID, "failed", "a backup of the hub was restored while it waited")
	})
}

func TestACommandStopsWaitingAfterItsTime(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.pressWhileAway(waiting(nil, "0 7 * * *"))
		hub.push.take()
		hub.sleep(11 * time.Hour)
		hub.wantPushes()
		hub.sleep(time.Hour + time.Second)
		hub.wantPushes("Restart the shop: Did not run: desk did not come back within 12 hours")
		hub.wantEnded(jobID, "failed", "desk did not come back within 12 hours")
	})
}

func TestACommandThatAsksFirstAsksAgainBeforeItRunsLate(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, runID := hub.pressWhileAway(waiting(map[string]any{"asksFirst": true}, ""))
		hub.wantPushes("Restart the shop: desk is offline. It asks again when it is back")
		hub.comesBack()
		hub.comesBack()
		hub.wantNothingRun()
		hub.wantPushes("Restart the shop: desk is back. Run it now?")
		if run := hub.lastRun(jobID); run.AsksSince == nil || run.WaitUntil == nil {
			t.Fatalf("the run is %+v", run)
		}
		hub.wantRunRefused(jobID, http.StatusConflict)

		confirmed := map[string]any{"confirmed": true}
		hub.goesAway()
		coretest.WantStatus(t, hub.api.Post("/jobs/"+jobID+"/runs", confirmed).Code, http.StatusAccepted)
		if run := hub.lastRun(jobID); run.ID != runID || run.AsksSince != nil || run.WaitUntil == nil {
			t.Fatalf("a yes while it is away again gives %+v", run)
		}
		hub.comesBack()
		hub.wantNothingRun()
		hub.wantPushes("Restart the shop: desk is back. Run it now?")
		coretest.WantStatus(t, hub.api.Post("/jobs/"+jobID+"/runs", confirmed).Code, http.StatusAccepted)
		hub.wantRanOnce(jobID, runID)
	})
}

func TestAQuestionThatNobodyAnswersEnds(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.pressWhileAway(waiting(map[string]any{"asksFirst": true}, ""))
		hub.comesBack()
		hub.sleep(12 * time.Hour)
		hub.wantEnded(jobID, "failed", "desk was back, but nobody said yes within 12 hours")
	})
}

func TestAWaitingCommandCanBeTakenOff(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, runID := hub.pressWhileAway(waiting(nil, ""))
		hub.push.take()
		stop := "/jobs/" + jobID + "/runs/" + runID + "/stop"
		coretest.WantStatus(t, hub.api.Post(stop).Code, http.StatusNoContent)
		hub.wantEnded(jobID, "skipped", "it was taken off")
		hub.wantPushes()
		coretest.WantStatus(t, hub.api.Post(stop).Code, http.StatusConflict)
	})
}

func TestAChangeTakesAWaitingCommandOff(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.pressWhileAway(waiting(nil, ""))
		hub.change(jobID, map[string]any{"name": "Another name"})
		if run := hub.lastRun(jobID); run.Status != "running" {
			t.Fatalf("a new name ended the run: %+v", run)
		}
		hub.change(jobID, map[string]any{"parameters": waiting(map[string]any{"line": "reboot"}, "")["parameters"]})
		hub.wantEnded(jobID, "skipped", "the command was changed")
	})
}

func TestAScheduleNeverHasTwoRunsThatWait(t *testing.T) {
	onCommands(t, func(hub *harness) {
		hub.goesAway()
		job := hub.create(waiting(nil, "0 9,10 * * *"))
		hub.sleepUntil("2026-03-02T10:00:30Z")
		runs := hub.runs(job.ID)
		if len(runs) != 2 || runs[0].WaitUntil == nil || runs[1].Status != "skipped" || runs[1].Message != "its next time came" {
			t.Fatalf("the runs are %+v", runs)
		}
		hub.wantPushes()
		hub.change(job.ID, map[string]any{"enabled": false})
		hub.wantEnded(job.ID, "skipped", "its schedule was turned off")
	})
}

func TestWakingStaysTheFirstChoice(t *testing.T) {
	onCommands(t, func(hub *harness) {
		hub.goesAway()
		job := hub.create(waiting(map[string]any{"wake": true}, ""))
		run := hub.runNow(job.ID)
		hub.sleep(time.Minute)
		hub.wantWoken(1)
		if now := hub.lastRun(job.ID); now.Message != "the computer is waking up" || now.WaitUntil != nil {
			t.Fatalf("while it wakes up the run is %+v", now)
		}
		hub.sleep(core.WakePatience)
		if now := hub.lastRun(job.ID); now.WaitUntil == nil || now.Message != "desk is not connected, and it did not come, although the hub tried to wake it" {
			t.Fatalf("after that the run is %+v", now)
		}
		hub.shell.taken()
		hub.comesBack()
		hub.wantRanOnce(job.ID, run.ID)
		hub.wantWoken(1)
	})
}

func (h *harness) failsWhileAway(more map[string]any) (jobID, runID string) {
	h.t.Helper()
	h.goesAway()
	job := h.create(command(more, ""))
	coretest.WantStatus(h.t, h.api.Post("/jobs/"+job.ID+"/runs", map[string]any{"confirmed": true}).Code, http.StatusAccepted)
	synctest.Wait()
	run := h.lastRun(job.ID)
	if run.Status != "failed" || run.Message != "desk is not connected" || !run.ComputerAway {
		h.t.Fatalf("the run is %+v", run)
	}
	h.wantPushes("Restart the shop: Did not run: desk is not connected")
	h.shell.taken()
	return job.ID, run.ID
}

func (h *harness) letWaitOnce(jobID string) JobRun {
	h.t.Helper()
	coretest.WantStatus(h.t, h.api.Post("/jobs/"+jobID+"/runs", map[string]any{"confirmed": true, "waitHours": 24}).Code, http.StatusAccepted)
	synctest.Wait()
	run := h.lastRun(jobID)
	if run.Status != "running" || run.WaitUntil == nil || run.WaitUntil.Sub(run.StartedAt) != 24*time.Hour || run.ComputerAway {
		h.t.Fatalf("the run is %+v", run)
	}
	h.shell.taken()
	return run
}

func TestACommandWithoutTheWishFailsAtOnce(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.failsWhileAway(nil)
		hub.wantEnded(jobID, "failed", "desk is not connected")
	})
}

func TestOneRunCanWaitForACommandThatDoesNot(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, failed := hub.failsWhileAway(nil)
		run := hub.letWaitOnce(jobID)
		if run.ID == failed {
			t.Fatal("the run that failed began again")
		}
		hub.wantPushes()
		hub.stop()
		hub.start()
		hub.comesBack()
		hub.wantRanOnce(jobID, run.ID)
		hub.wantPushes("Restart the shop: Done on desk")
		hub.goesAway()
		if again := hub.runNow(jobID); again.ID == run.ID {
			t.Fatal("the next press goes on with the run that ended")
		}
		synctest.Wait()
		hub.wantEnded(jobID, "failed", "desk is not connected")
	})
}

func TestOneRunThatWaitsEndsAfterItsOwnTime(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.failsWhileAway(nil)
		hub.letWaitOnce(jobID)
		hub.sleep(24*time.Hour + time.Second)
		if run := hub.lastRun(jobID); !run.ComputerAway {
			t.Fatalf("the run is %+v", run)
		}
		hub.wantEnded(jobID, "failed", "desk did not come back within 24 hours")
	})
}

func TestOneRunThatWaitsKeepsItsTimeWhenTheLinkBreaksAgain(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.failsWhileAway(nil)
		run := hub.letWaitOnce(jobID)
		hub.links.mutex.Lock()
		hub.links.linked = []string{"node-1"}
		hub.links.mutex.Unlock()
		hub.service.NodeChanged(t.Context(), "node-1", []nodelink.Capability{nodelink.CapabilityTerminal})
		hub.sleep(time.Minute)
		if now := hub.lastRun(jobID); now.ID != run.ID || now.WaitUntil == nil || !now.WaitUntil.Equal(*run.WaitUntil) {
			t.Fatalf("the run is %+v", now)
		}
		hub.shell.taken()
		hub.comesBack()
		hub.wantRanOnce(jobID, run.ID)
	})
}

func TestOneRunThatWaitsOutlastsTheNextTimeOfItsSchedule(t *testing.T) {
	onCommands(t, func(hub *harness) {
		hub.goesAway()
		job := hub.create(command(nil, "0 9 * * *"))
		hub.sleepUntil("2026-03-02T09:00:30Z")
		hub.wantEnded(job.ID, "failed", "desk is not connected")
		hub.goesAway()
		run := hub.letWaitOnce(job.ID)
		hub.sleepUntil("2026-03-03T09:00:10Z")
		if now := hub.lastRun(job.ID); now.ID != run.ID || now.WaitUntil == nil || !now.WaitUntil.Equal(*run.WaitUntil) {
			t.Fatalf("after the next time of the schedule the run is %+v", now)
		}
		hub.shell.taken()
		hub.comesBack()
		hub.wantRanOnce(job.ID, run.ID)
		hub.sleepUntil("2026-03-04T09:00:30Z")
		if now := hub.lastRun(job.ID); now.ID == run.ID || now.Trigger != "schedule" || now.Status != "succeeded" {
			t.Fatalf("the time after that gives %+v", now)
		}
	})
}

func TestOneRunThatWaitsAlsoAsksFirst(t *testing.T) {
	onCommands(t, func(hub *harness) {
		jobID, _ := hub.failsWhileAway(map[string]any{"asksFirst": true})
		coretest.WantStatus(t, hub.api.Post("/jobs/"+jobID+"/runs", map[string]any{"waitHours": 24}).Code, http.StatusConflict)
		run := hub.letWaitOnce(jobID)
		hub.comesBack()
		hub.wantNothingRun()
		hub.wantPushes("Restart the shop: desk is back. Run it now?")
		hub.sleep(24 * time.Hour)
		if now := hub.lastRun(jobID); now.ID != run.ID || now.ComputerAway {
			t.Fatalf("the run is %+v", now)
		}
		hub.wantEnded(jobID, "failed", "desk was back, but nobody said yes within 24 hours")
	})
}
