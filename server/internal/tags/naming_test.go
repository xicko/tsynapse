package tags

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type namedTag struct {
	Kind core.ActionKind `json:"kind"`
	Name wording.Text    `json:"name"`
}

func TestATagIsNamedAsTheAppNamesIt(t *testing.T) {
	t.Parallel()
	content, err := os.ReadFile("testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []namedTag
	if err := json.Unmarshal(content, &examples); err != nil {
		t.Fatal(err)
	}
	actions := map[core.ActionKind]core.Action{core.ActionWake: wakeDesk, core.ActionRunJob: runReport, core.ActionStartRules: startRules}
	bench := newBench(t)
	for _, example := range examples {
		for _, maker := range wording.Languages {
			made := bench.create(example.Name.In(maker), actions[example.Kind])
			named, err := bench.service.NameOf(t.Context(), made.Tag.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, reader := range wording.Languages {
				list, err := bench.service.list(wording.ForReader(t.Context(), reader), &core.PageInput{Limit: 1})
				if err != nil {
					t.Fatal(err)
				}
				if want, got := example.Name.In(reader), list.Body.Items[0].Name; got != want || named.In(reader) != want {
					t.Errorf("made in %d and read in %d, it is %q in the list and %q in a rule, want %q", maker, reader, got, named.In(reader), want)
				}
			}
		}
	}
}

func TestWhatATagDoesTellsItsNameInEveryLanguage(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.tap(bench.create("Wake desk", wakeDesk).Code, false)
	if from := bench.actions.sources[0].Name; from != wording.Say("Wake %s", wording.AsIs("desk")) {
		t.Errorf("what it does comes from %q and %q", from, from.In(wording.Mongolian))
	}
}

func TestATagKeepsANameOfItsOwn(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	made := bench.create("Wake desk", wakeDesk)
	coretest.WantStatus(t, bench.api.Patch("/tags/"+made.Tag.ID, map[string]any{"name": "Door"}).Code, http.StatusOK)
	if named, err := bench.service.NameOf(t.Context(), made.Tag.ID); err != nil || named != wording.AsIs("Door") {
		t.Errorf("a tag with a name of its own is called %q: %v", named.In(wording.Mongolian), err)
	}
	for own, action := range map[string]core.Action{"STICKER": startRules, "sticker": startRules, "WAKE desk": wakeDesk} {
		if named, err := bench.service.NameOf(t.Context(), bench.create(own, action).Tag.ID); err != nil || named != wording.AsIs(own) {
			t.Errorf("a tag that somebody called %q is called %q: %v", own, named.In(wording.Mongolian), err)
		}
	}
	other := bench.create("Wake desk", wakeDesk)
	bench.actions.forget(wakeDesk)
	if named, err := bench.service.NameOf(t.Context(), other.Tag.ID); err != nil || named != wording.AsIs("Wake desk") {
		t.Errorf("a tag of something that is gone is called %q: %v", named.In(wording.Mongolian), err)
	}
}
