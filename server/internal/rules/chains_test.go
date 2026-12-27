package rules

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

var jobFailed = core.Moment{Kind: core.MomentJobFailed, JobID: jobID}

func (b *bench) wantTold(want ...string) {
	b.t.Helper()
	var told []string
	for _, message := range b.Push.Sent() {
		told = append(told, message.Title.String()+": "+message.Body.String())
	}
	if !slices.Equal(told, want) {
		b.t.Fatalf("the owner was told %q, want %q", told, want)
	}
}

func TestARuleStartsAnotherOneButNeverInACircle(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	arrives := bench.create("Arrive", comesHome, wakeDesk)
	report := bench.create("Report", deskOn, runReport)
	again := bench.create("Again", RuleTrigger{Kind: core.MomentJobFailed, JobID: jobID}, wakeDesk)

	bench.happen(comesHome)
	bench.now = bench.now.Add(2 * time.Minute)
	bench.happen(deskOn)
	bench.tell(jobFailed)
	bench.wantRan(wakeDesk, runReport, wakeDesk)
	bench.wantTold()

	bench.now = bench.now.Add(2 * time.Minute)
	bench.happen(deskOn)
	bench.wantRan()
	bench.wantRuns(report, "skipped: It stops here, because the rules would start each other again and again: “Arrive”, then “Report”, then “Again”, then “Report”", "done: Did Report")
	circle := "Rules start each other again and again: “Arrive”, then “Report”, then “Again”, then “Report”. The last one did not run. Press to change it."
	bench.wantTold(circle)
	if told := bench.Push.Sent()[0]; told.Data["ruleId"] != report.ID || told.Category != "rules" {
		t.Errorf("the message is %+v", told)
	}
	bench.happen(deskOn)
	bench.wantTold(circle)

	bench.now = bench.now.Add(comingFor + time.Second)
	bench.happen(deskOn)
	bench.wantRan(runReport)
	bench.wantRuns(arrives, "done: Did desk")
	bench.wantRuns(again, "done: Did desk")
}

func TestARuleDoesNotStartItselfThroughItsJob(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.actions.worksOn = deskID
	bench.create("Update", deskOn, runReport)
	bench.happen(deskOn)
	bench.now = bench.now.Add(time.Hour)
	bench.happen(deskOn)
	bench.tell(core.Moment{Kind: core.MomentJobFailed, JobID: jobID, IsNoNews: true})
	bench.now = bench.now.Add(comingFor)
	bench.happen(deskOn)
	bench.wantRan(runReport)
	bench.wantTold("Rules start each other again and again: “Update”, then “Update”. The last one did not run. Press to change it.")
	bench.now = bench.now.Add(time.Second)
	bench.happen(deskOn)
	bench.wantRan(runReport)
}

func TestTheNewsOfACircleStartsNoRuleInAnyLanguage(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.actions.worksOn = deskID
	bench.create("Update", deskOn, runReport)
	named := bench.create("Named", RuleTrigger{Kind: core.MomentMessage, Words: "update"}, wakeDesk)
	bench.happen(deskOn)
	bench.happen(deskOn)
	bench.wantRan(runReport)
	told := bench.Push.Sent()[0]
	for _, spoken := range wording.Languages {
		bench.arrive("com.example.push", told.Title.In(spoken), told.Body.In(spoken))
	}
	bench.wantRan()
	echo := "skipped: A message from a rule starts no other rule, and this one came from “Update”"
	bench.wantRuns(named, echo)
}

func TestAFailedJobIsRunAgainOnce(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	again := bench.create("Again", RuleTrigger{Kind: core.MomentJobFailed, JobID: jobID}, runReport)
	refused := "skipped: It stops here, because the rules would start each other again and again: “Again”, then “Again”"
	bench.tell(jobFailed)
	bench.now = bench.now.Add(5 * time.Hour)
	bench.tell(jobFailed)
	bench.wantRan(runReport)
	bench.wantRuns(again, refused, "done: Did Report")
	bench.tell(jobFailed)
	bench.wantRan(runReport)
	bench.wantRuns(again, "done: Did Report", refused, "done: Did Report")
}

func TestAChainHasAnEnd(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	device := func(place int) string { return fmt.Sprintf("n%d", place) }
	for place := range longestChain + 1 {
		bench.Devices.Items = append(bench.Devices.Items, core.Device{ID: device(place), Name: device(place) + ".example.ts.net"})
	}
	var last Rule
	for place := range longestChain + 1 {
		wake := core.Action{Kind: core.ActionWake, DeviceID: device(place + 1)}
		bench.actions.names[wake] = wording.AsIs(wake.DeviceID)
		last = bench.create(fmt.Sprintf("Rule %d", place+1), RuleTrigger{Kind: core.MomentDeviceOn, DeviceID: device(place)}, wake)
	}
	for place := range longestChain + 1 {
		bench.tell(core.Moment{Kind: core.MomentDeviceOn, DeviceID: device(place)})
	}
	if ran := len(bench.actions.ran); ran != longestChain {
		t.Fatalf("%d rules ran in a row", ran)
	}
	order := "“Rule 1”, then “Rule 2”, then “Rule 3”, then “Rule 4”, then “Rule 5”, then “Rule 6”"
	bench.wantRuns(last, "skipped: It stops here, because 5 rules started each other: "+order)
	bench.wantTold("Many rules started each other: " + order + ". The last one did not run. Press to change it.")
}

func TestAChainKeepsTheLockItBeganWith(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.create("Door", RuleTrigger{Kind: core.MomentTag, TagID: tagID}, wakeDesk)
	report := bench.create("Report", deskOn, runReport)
	bench.tell(core.Moment{Kind: core.MomentTag, TagID: tagID, IsLocked: true})
	bench.happen(deskOn)
	bench.wantRan(wakeDesk)
	bench.wantRuns(report, "skipped: The app lock was closed, and this starts an agent")
	bench.now = bench.now.Add(comingFor + time.Second)
	bench.happen(deskOn)
	bench.wantRan(runReport)
}

func TestTheRulesOfSomebodyElseAreNotNamed(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.service.dependencies.Config.AllowedLogins = []string{coretest.Caller.Login, "other@example.com"}
	mine := bench.create("Mine", deskOn, runReport)
	owner := bench.api
	bench.api = bench.serve(identity.Caller{DeviceID: "n8", Login: "other@example.com"})
	theirs := bench.create("Theirs", RuleTrigger{Kind: core.MomentJobFailed, JobID: jobID}, wakeDesk)
	bench.api = owner
	bench.happen(deskOn)
	bench.tell(jobFailed)
	bench.happen(deskOn)
	bench.wantRan(runReport, wakeDesk)
	bench.wantRuns(mine, "skipped: It stops here, because the rules would start each other again and again: “Mine”, then a rule of somebody else, then “Mine”", "done: Did Report")
	coretest.WantStatus(t, owner.Get("/rules/"+theirs.ID).Code, 404)
}
