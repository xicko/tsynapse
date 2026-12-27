package rules

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/rules/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type namedRule struct {
	Trigger     RuleTrigger  `json:"trigger"`
	TriggerName wording.Text `json:"triggerName"`
	Actions     []struct {
		Kind       core.ActionKind `json:"kind"`
		TargetName wording.Text    `json:"targetName"`
	} `json:"actions"`
	Name wording.Text `json:"name"`
}

func TestARuleIsNamedAsTheAppNamesIt(t *testing.T) {
	t.Parallel()
	content, err := os.ReadFile("testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []namedRule
	if err := json.Unmarshal(content, &examples); err != nil {
		t.Fatal(err)
	}
	for _, example := range examples {
		names := partNames{trigger: example.TriggerName}
		var actions []core.Action
		for _, action := range example.Actions {
			actions = append(actions, core.Action{Kind: action.Kind})
			names.targets = append(names.targets, action.TargetName)
		}
		for _, maker := range wording.Languages {
			if got := names.nameFor(store.Rule{Name: example.Name.In(maker)}, example.Trigger, actions); got != example.Name {
				t.Errorf("the hub names it %q and %q, want %q and %q", got, got.In(wording.Mongolian), example.Name, example.Name.In(wording.Mongolian))
			}
		}
		older := store.Rule{Name: withSmallStart(example.Name).In(wording.Mongolian)}
		if got := names.nameFor(older, example.Trigger, actions); got != example.Name {
			t.Errorf("a rule that was made with a small first letter is called %q", got.In(wording.Mongolian))
		}
		for _, own := range []string{"Arrive", strings.ToUpper(example.Name.String()), strings.ToUpper(example.Name.In(wording.Mongolian))} {
			if got := names.nameFor(store.Rule{Name: own}, example.Trigger, actions); got != wording.AsIs(own) {
				t.Errorf("a rule that somebody called %q is called %q", own, got.In(wording.Mongolian))
			}
		}
	}
}

func TestANameFollowsTheReaderFromTheListToThePhone(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	want := map[wording.Language]string{
		wording.English:   "When desk turns off, run Report",
		wording.Mongolian: "desk унтрахад Report-г эхлүүлэх",
	}
	for _, maker := range wording.Languages {
		rule := bench.create(want[maker], deskOff, runReport)
		bench.happen(deskOff)
		title := bench.actions.sources[len(bench.actions.sources)-1].Name
		for _, reader := range wording.Languages {
			shown, err := bench.service.get(wording.ForReader(bench.asCaller(), reader), &PathInput{RuleID: rule.ID})
			if err != nil {
				t.Fatal(err)
			}
			if shown.Body.Name != want[reader] || title.In(reader) != want[reader] {
				t.Errorf("made in %d and read in %d, it is %q in the list and %q on a phone", maker, reader, shown.Body.Name, title.In(reader))
			}
		}
		coretest.WantStatus(t, bench.api.Delete("/rules/"+rule.ID).Code, http.StatusNoContent)
	}
}

func TestARuleKeepsItsNameWhenWhatItNamesIsGone(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	rule := bench.create("When desk turns off, run Report", deskOff, runReport)
	delete(bench.actions.names, runReport)
	if got := bench.read(rule).Name; got != rule.Name {
		t.Errorf("the rule is called %q", got)
	}
}
