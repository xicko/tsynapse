package rules

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (b *bench) asCaller() context.Context {
	return identity.WithCaller(b.t.Context(), coretest.Caller)
}

func TestASuggestedRuleIsOneSentence(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	pause, resume, ring := core.Action{Kind: core.ActionPauseAgents}, core.Action{Kind: core.ActionResumeAgents}, core.Action{Kind: core.ActionRing, DeviceID: phoneID}
	bench.actions.names[pause], bench.actions.names[resume], bench.actions.names[ring] = wording.Say("all agents"), wording.Say("all agents"), wording.AsIs("phone")
	bench.actions.names[sayUrgent] = wording.AsIs(sayUrgent.Text)
	for want, suggested := range map[string]core.SuggestedRule{
		"When phone comes home, wake desk":                                         {Trigger: comesHome, Actions: []core.Action{wakeDesk}},
		"When phone leaves home, pause all agents, run Report and ring phone":      {Trigger: RuleTrigger{Kind: core.MomentAway, DeviceID: phoneID}, Actions: []core.Action{pause, runReport, ring}},
		"When desk goes off, let all agents go on":                                 {Trigger: deskOff, Actions: []core.Action{resume}},
		"When a message with “urgent” comes, ring phone and send “This is urgent”": {Trigger: RuleTrigger{Kind: core.MomentMessage, Words: "urgent"}, Actions: []core.Action{ring, sayUrgent}},
		"When the disk of a computer is full, run Report":                          {Trigger: RuleTrigger{Kind: core.MomentProblem, Problem: "disk"}, Actions: []core.Action{runReport}},
		"When there is a problem, run Report":                                      {Trigger: RuleTrigger{Kind: core.MomentProblem}, Actions: []core.Action{runReport}},
		"When Report fails, ring phone":                                            {Trigger: RuleTrigger{Kind: core.MomentJobFailed, JobID: jobID}, Actions: []core.Action{ring}},
		"When an agent on desk is done, ring phone":                                {Trigger: RuleTrigger{Kind: core.MomentAgentDone, DeviceID: deskID}, Actions: []core.Action{ring}},
		"When Door is tapped, pause all agents":                                    {Trigger: RuleTrigger{Kind: core.MomentTag, TagID: tagID}, Actions: []core.Action{pause}},
	} {
		if got, err := bench.service.InWords(bench.asCaller(), suggested); err != nil || got.String() != want {
			t.Errorf("said %q, %v, want %q", got, err, want)
		}
	}
}

func TestASuggestedRuleRunsForThePersonWhoAsked(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	id, inTheWay, err := bench.service.TurnOn(bench.asCaller(), core.SuggestedRule{Trigger: comesHome, Actions: []core.Action{wakeDesk}})
	if err != nil || len(inTheWay) != 0 {
		t.Fatalf("turned on with %q in the way, %v", inTheWay, err)
	}
	rule := bench.read(Rule{ID: id})
	if !rule.Enabled || rule.Name != "When phone comes home, wake desk" || rule.MostPerHour != core.UsualRunsPerHour {
		t.Fatalf("made %+v", rule)
	}
	bench.happen(comesHome)
	bench.wantRan(wakeDesk)

	long := core.Action{Kind: core.ActionMessage, Text: strings.Repeat("ä", 500)}
	bench.actions.names[long] = wording.AsIs(long.Text)
	id, _, err = bench.service.TurnOn(bench.asCaller(), core.SuggestedRule{Trigger: comesHome, Actions: []core.Action{long}})
	if err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, bench.api.Patch("/rules/"+id, map[string]any{"name": bench.read(Rule{ID: id}).Name}).Code, http.StatusOK)
}

func TestASuggestedRuleTellsWhatStandsInItsWay(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.actions.failures[wakeDesk] = huma.Error409Conflict("no network card of it is known")
	_, inTheWay, err := bench.service.TurnOn(bench.asCaller(), core.SuggestedRule{Trigger: comesHome, Actions: []core.Action{wakeDesk, runReport}})
	if want := []string{"Does desk: No network card of it is known"}; err != nil || !slices.Equal(inTheWay, want) {
		t.Fatalf("told %q, %v, want %q", inTheWay, err, want)
	}
}

func TestASuggestedRuleThatCannotWorkSaysWhy(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	for name, one := range map[string]struct {
		suggested core.SuggestedRule
		want      string
	}{
		"nothing to do":  {core.SuggestedRule{Trigger: comesHome}, string(errNoDeeds)},
		"too much to do": {core.SuggestedRule{Trigger: comesHome, Actions: []core.Action{wakeDesk, wakeDesk, wakeDesk, wakeDesk}}, string(errNoDeeds)},
		"too often":      {core.SuggestedRule{Trigger: comesHome, Actions: []core.Action{wakeDesk}, MostPerHour: core.MostRunsPerHour + 1}, string(errPerHour)},
		"a long name":    {core.SuggestedRule{Trigger: comesHome, Actions: []core.Action{wakeDesk}, Name: strings.Repeat("a", longestName+1)}, string(errTooLong)},
		"full moon":      {core.SuggestedRule{Trigger: RuleTrigger{Kind: "full-moon", DeviceID: deskID}, Actions: []core.Action{wakeDesk}}, string(errNoSuch)},
		"a desk at home": {core.SuggestedRule{Trigger: RuleTrigger{Kind: core.MomentHome, DeviceID: deskID}, Actions: []core.Action{wakeDesk}}, "The rule cannot work like this. trigger.deviceId: Only a phone or tablet of your own tells whether it is at home."},
	} {
		var told core.AgentRefusalError
		if _, _, err := bench.service.TurnOn(bench.asCaller(), one.suggested); !errors.As(err, &told) || string(told) != one.want {
			t.Errorf("%s: %v, want %q", name, err, one.want)
		}
	}
	nobody := identity.WithCaller(t.Context(), identity.Caller{Tags: []string{"tag:server"}})
	if _, err := bench.service.InWords(nobody, core.SuggestedRule{Trigger: deskOff, Actions: []core.Action{wakeDesk}}); !errors.Is(err, errNoPerson) {
		t.Errorf("without a login: %v", err)
	}
	for range mostRules {
		bench.create("Off", deskOff, runReport)
	}
	if _, _, err := bench.service.TurnOn(bench.asCaller(), core.SuggestedRule{Trigger: deskOff, Actions: []core.Action{wakeDesk}}); err == nil || !strings.HasPrefix(err.Error(), "There are 50 rules already") {
		t.Errorf("one rule too many: %v", err)
	}
}
