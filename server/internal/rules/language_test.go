package rules

import (
	"errors"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type told struct {
	trigger, target, trial, step, run string
}

func (b *bench) readIn(reader wording.Language, rule Rule) told {
	b.t.Helper()
	ctx := wording.ForReader(b.asCaller(), reader)
	shown, err := b.service.get(ctx, &PathInput{RuleID: rule.ID})
	if err != nil {
		b.t.Fatal(err)
	}
	trial, err := b.service.try(ctx, &PathInput{RuleID: rule.ID})
	if err != nil {
		b.t.Fatal(err)
	}
	last := trial.Body.Steps[len(trial.Body.Steps)-1]
	return told{trigger: shown.Body.TriggerName, target: shown.Body.Actions[0].TargetName, trial: trial.Body.Steps[0].Text, step: last.Problem, run: shown.Body.LastRun.Message}
}

func TestARuleIsToldInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	pause := core.Action{Kind: core.ActionPauseAgents}
	bench.actions.names[pause] = wording.Say("all agents")
	bench.actions.failures[runReport] = errors.New("password=secret")
	rule := bench.create("Hot", RuleTrigger{Kind: core.MomentProblem, Problem: "heat"}, pause, runReport)
	bench.tell(core.Moment{Kind: core.MomentProblem, DeviceID: deskID, Problem: "heat"})
	for reader, want := range map[wording.Language]told{
		wording.English: {
			trigger: "A computer is too hot", target: "all agents", trial: "Does all agents", step: "Something went wrong in the hub",
			run: "Did all agents\nDid Report: Something went wrong in the hub",
		},
		wording.Mongolian: {
			trigger: "Компьютер хэт халсан", target: "бүх агент", trial: "Does бүх агент", step: "Хабд алдаа гарлаа",
			run: "Did бүх агент\nDid Report: Хабд алдаа гарлаа",
		},
	} {
		if got := bench.readIn(reader, rule); got != want {
			t.Errorf("language %d reads %+v, want %+v", reader, got, want)
		}
	}
}

func TestARunOfTheVersionBeforeKeepsItsWords(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	rule := bench.create("Off", deskOff, runReport)
	bench.happen(deskOff)
	if _, err := bench.Dependencies.Database.Exec(t.Context(), "UPDATE rule_runs SET texts = '{}', message = 'Started Report'"); err != nil {
		t.Fatal(err)
	}
	for _, reader := range wording.Languages {
		if got := bench.readIn(reader, rule).run; got != "Started Report" {
			t.Errorf("language %d reads %q", reader, got)
		}
	}
}

func TestASuggestedRuleHasItsSentenceInMongolian(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	pause := core.Action{Kind: core.ActionPauseAgents}
	bench.actions.names[pause], bench.actions.names[sayUrgent] = wording.Say("all agents"), wording.AsIs(sayUrgent.Text)
	for want, suggested := range map[string]core.SuggestedRule{
		"phone гэртээ ирэхэд desk-г асаах": {Trigger: comesHome, Actions: []core.Action{wakeDesk}},
		"“компьютер хэт халсан” гэсэн асуудал гарахад бүх агентыг түр зогсоох":        {Trigger: RuleTrigger{Kind: core.MomentProblem, Problem: "heat"}, Actions: []core.Action{pause}},
		"“urgent” гэсэн мэдэгдэл ирэхэд “This is urgent” гэж илгээх":                  {Trigger: RuleTrigger{Kind: core.MomentMessage, Words: "urgent"}, Actions: []core.Action{sayUrgent}},
		"desk унтрахад Report-г эхлүүлэх, desk-г асаах болон бүх агентыг түр зогсоох": {Trigger: deskOff, Actions: []core.Action{runReport, wakeDesk, pause}},
	} {
		if got, err := bench.service.InWords(bench.asCaller(), suggested); err != nil || got.In(wording.Mongolian) != want {
			t.Errorf("said %q, %v, want %q", got.In(wording.Mongolian), err, want)
		}
	}
}
