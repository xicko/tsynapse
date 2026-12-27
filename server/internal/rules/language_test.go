package rules

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type told struct {
	trigger, target, trial, step, run string
}

func (b *bench) readIn(spoken string, rule Rule) told {
	b.t.Helper()
	shown := coretest.AnswerIn[Rule](b.t, spoken, b.service, http.MethodGet, "/rules/"+rule.ID, nil)
	trial := coretest.AnswerIn[RuleTrial](b.t, spoken, b.service, http.MethodPost, "/rules/"+rule.ID+"/trials", nil)
	runs := coretest.AnswerIn[core.Page[RuleRun]](b.t, spoken, b.service, http.MethodGet, "/rules/"+rule.ID+"/runs", nil)
	if shown.LastRun.Message != runs.Items[0].Message {
		b.t.Errorf("the list says %q and the rule %q", runs.Items[0].Message, shown.LastRun.Message)
	}
	return told{trigger: shown.TriggerName, target: shown.Actions[0].TargetName, trial: trial.Steps[0].Text, step: trial.Steps[len(trial.Steps)-1].Problem, run: shown.LastRun.Message}
}

func TestARuleIsToldInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	pause := core.Action{Kind: core.ActionPauseAgents}
	for _, test := range []struct {
		failure  error
		en, inMn string
	}{
		{errors.New("password=secret"), "Something went wrong in the hub", "Хабд алдаа гарлаа"},
		{huma.Error409Conflict("the agent did not start. Its page says why"), "The agent did not start. Its page says why", "Агент эхэлсэнгүй. Шалтгаан нь хуудсан дээр нь бий"},
		{huma.Error409Conflict("Runs out of memory"), "Runs out of memory", "Runs out of memory"},
	} {
		bench := newBench(t)
		bench.actions.names[pause] = wording.Say("all agents")
		bench.actions.failures[runReport] = test.failure
		rule := bench.create("Hot", RuleTrigger{Kind: core.MomentProblem, Problem: "heat"}, pause, runReport)
		bench.tell(core.Moment{Kind: core.MomentProblem, DeviceID: deskID, Problem: "heat"})
		for spoken, want := range map[string]told{
			"en": {trigger: "A computer is too hot", target: "all agents", trial: "Does all agents", step: test.en, run: "Did all agents\nDid Report: " + test.en},
			"mn": {trigger: "Компьютер хэт халсан", target: "бүх агент", trial: "Does бүх агент", step: test.inMn, run: "Did бүх агент\nDid Report: " + test.inMn},
		} {
			if got := bench.readIn(spoken, rule); got != want {
				t.Errorf("%s reads %+v, want %+v", spoken, got, want)
			}
		}
	}
}

func TestARunOfTheVersionBeforeKeepsItsWords(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	rule := bench.create("Off", deskOff, runReport)
	bench.happen(deskOff)
	const before = "Waking desk\nStarted Report"
	if _, err := bench.Dependencies.Database.Exec(t.Context(), "UPDATE rule_runs SET texts = '{}', message = $1", before); err != nil {
		t.Fatal(err)
	}
	for _, spoken := range []string{"en", "mn"} {
		if got := bench.readIn(spoken, rule).run; got != before {
			t.Errorf("%s reads %q", spoken, got)
		}
	}
}

func TestARunFromBeforeTheUpdateIsTranslatedWhenItIsSkippedAgain(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	rule := bench.change(bench.create("Off", deskOff, runReport), map[string]any{"mostPerHour": 1})
	bench.happen(deskOff)
	bench.happen(deskOff)
	if _, err := bench.Dependencies.Database.Exec(t.Context(), "UPDATE rule_runs SET texts = '{}'"); err != nil {
		t.Fatal(err)
	}
	bench.happen(deskOff)
	last := coretest.AnswerIn[Rule](t, "mn", bench.service, http.MethodGet, "/rules/"+rule.ID, nil).LastRun
	if last.Count != 2 || last.Message != "Сүүлийн нэг цагт ажиллаж болох дээд тоондоо хүрсэн" {
		t.Errorf("the last run is %+v", last)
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
