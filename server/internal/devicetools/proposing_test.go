package devicetools

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type fakeRules struct {
	parts    core.RuleParts
	made     []core.SuggestedRule
	logins   []string
	inTheWay []string
}

func (r *fakeRules) Parts(context.Context) (core.RuleParts, error) {
	return r.parts, nil
}

func (r *fakeRules) InWords(_ context.Context, suggested core.SuggestedRule) (wording.Text, error) {
	return wording.AsIs("When " + string(suggested.Trigger.Kind) + " " + suggested.Trigger.DeviceID + suggested.Trigger.JobID + ", " + string(suggested.Actions[0].Kind) + " " + suggested.Actions[0].DeviceID), nil
}

func (r *fakeRules) TurnOn(ctx context.Context, suggested core.SuggestedRule) (ruleID string, inTheWay []string, err error) {
	caller, _ := identity.FromContext(ctx)
	r.logins = append(r.logins, caller.Login)
	r.made = append(r.made, suggested)
	return "r1", r.inTheWay, nil
}

func newProposing() (*fakeRules, *Service) {
	_, service := newTailnet()
	rules := &fakeRules{parts: core.RuleParts{
		Jobs:     []core.Named{{ID: "j1", Name: "Report"}, {ID: "j2", Name: "Clean up"}, {ID: "j3", Name: "clean up"}},
		Problems: []core.Named{{ID: "disk", Name: "The disk of a computer is full"}},
	}}
	service.rules = rules
	return rules, service
}

func proposal(wanted nodelink.DeviceRuleAsk, approved *nodelink.AgentCrewQuestion) core.DeviceAsk {
	arguments, _ := json.Marshal(wanted)
	return core.DeviceAsk{NodeID: "n1", Tool: nodelink.DeviceRule, Arguments: arguments, Approved: approved, Asker: identity.Caller{Login: "ada@example.com"}}
}

func TestARuleOfAnAgentIsTurnedOnOnlyAfterAYes(t *testing.T) {
	t.Parallel()
	rules, service := newProposing()
	wanted := nodelink.DeviceRuleAsk{When: "device-on", Device: "Attic\n- desk", Do: []nodelink.DeviceDeed{{Kind: "wake", Device: "server"}, {Kind: "run-job", Job: " report "}}, Name: "Up\nand up"}
	asked, err := service.Use(t.Context(), proposal(wanted, nil))
	want := nodelink.AgentCrewQuestion{Title: "Turn on a rule", Text: "rule: When device-on n2, wake n3\nat most: 6 times an hour\nname: \"Up\\nand up\""}
	if err != nil || asked.Question == nil || *asked.Question != want || len(rules.made) != 0 {
		t.Fatalf("the owner is asked %+v, %v, and %v is made", asked.Question, err, rules.made)
	}
	often := wanted
	often.MostPerHour = 60
	if again, err := service.Use(t.Context(), proposal(often, &want)); err != nil || again.Question == nil || len(rules.made) != 0 {
		t.Fatalf("a yes for another limit counts: %+v, %v", again, err)
	}
	done, err := service.Use(t.Context(), proposal(wanted, &want))
	made := []core.SuggestedRule{{
		Name: "Up\nand up", Trigger: core.RuleTrigger{Kind: core.MomentDeviceOn, DeviceID: "n2"},
		Actions: []core.Action{{Kind: core.ActionWake, DeviceID: "n3"}, {Kind: core.ActionRunJob, JobID: "j1"}},
	}}
	if err != nil || !strings.HasPrefix(done.Text, "The rule is on: When device-on n2, wake n3.") || !reflect.DeepEqual(rules.made, made) || !slices.Equal(rules.logins, []string{"ada@example.com"}) {
		t.Fatalf("after the yes: %+v, %v, made %+v for %v", done, err, rules.made, rules.logins)
	}
	if entries := recorded(service); !slices.Equal(entries, []coretest.AuditEntry{{Action: ruleAction, Target: "r1", Outcome: core.Succeeded}}) {
		t.Fatalf("recorded %+v", entries)
	}
	rules.inTheWay = []string{"Wakes server: No network card of it is known", "Runs Report: It is turned off"}
	if done, err := service.Use(t.Context(), proposal(wanted, &want)); err != nil || !strings.HasSuffix(done.Text, " tell the owner why. Wakes server: No network card of it is known. Runs Report: It is turned off.") {
		t.Fatalf("what stands in the way: %+v, %v", done, err)
	}
}

func TestAnAgentIsToldWhatARuleCanName(t *testing.T) {
	t.Parallel()
	rules, service := newProposing()
	wake := []nodelink.DeviceDeed{{Kind: "wake", Device: "server"}}
	for name, one := range map[string]struct {
		wanted nodelink.DeviceRuleAsk
		want   error
	}{
		"hidden device":   {nodelink.DeviceRuleAsk{When: "device-on", Device: "diary", Do: wake}, errUnknownDevice},
		"hidden computer": {nodelink.DeviceRuleAsk{When: "device-on", Device: "desk", Do: []nodelink.DeviceDeed{{Kind: "wake", Device: "diary"}}}, errUnknownDevice},
		"unknown problem": {nodelink.DeviceRuleAsk{When: "problem", Problem: "rain", Do: wake}, core.AgentRefusalError("There is no such problem. There are: The disk of a computer is full.")},
		"no job":          {nodelink.DeviceRuleAsk{When: "job-failed", Do: wake}, core.AgentRefusalError("There is no such job. There are: Report; Clean up; clean up.")},
		"two jobs":        {nodelink.DeviceRuleAsk{When: "device-on", Device: "desk", Do: []nodelink.DeviceDeed{{Kind: "run-job", Job: "Clean Up"}}}, core.AgentRefusalError("Several are called that, so the rule cannot name this job. The owner has to rename one first.")},
		"no tag":          {nodelink.DeviceRuleAsk{When: "tag", Tag: "Door", Do: wake}, core.AgentRefusalError("There is no tag yet, and only the owner can make one.")},
	} {
		if answer, err := service.Use(t.Context(), proposal(one.wanted, nil)); !errors.Is(err, one.want) || answer.Question != nil {
			t.Errorf("%s: %+v, %v, want %v", name, answer, err, one.want)
		}
	}
	rules.parts.Jobs = slices.Repeat([]core.Named{{ID: "j1", Name: "Report"}}, mostListed+2)
	if _, err := service.Use(t.Context(), proposal(nodelink.DeviceRuleAsk{When: "job-done", Job: "x", Do: wake}, nil)); err == nil || !strings.HasSuffix(err.Error(), "There are 2 more.") {
		t.Errorf("a long list says %v", err)
	}
}

func TestTheTaskOfASuggestedAgentIsNoMessage(t *testing.T) {
	t.Parallel()
	_, service := newProposing()
	suggested, err := service.suggestedBy(t.Context(), nodelink.DeviceRuleAsk{When: "problem", Do: []nodelink.DeviceDeed{{Kind: "start-agent", Text: " Look "}, {Kind: "message", Text: "Full"}}})
	if want := []core.Action{{Kind: core.ActionStartAgent, Task: "Look"}, {Kind: core.ActionMessage, Text: "Full"}}; err != nil || !slices.Equal(suggested.Actions, want) {
		t.Fatalf("suggested %+v, %v", suggested.Actions, err)
	}
}
