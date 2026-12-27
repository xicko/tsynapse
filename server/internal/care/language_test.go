package care

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func withoutLink() core.Finding {
	const name = "desk"
	return core.Finding{
		Subject: name, Level: 1, Sure: true,
		Title:  wording.Say("%s is on, but tsynapse does not run there", name),
		Action: wording.Say("Open its page to see what is missing."),
		Over:   wording.Say("tsynapse runs on %s again.", name),
	}
}

func TestAProblemIsToldAndEndedInEveryLanguage(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", withoutLink())
	bench.look(1)
	over := withoutLink()
	over.Level = 0
	bench.find("disk", over)
	bench.start()
	bench.look(2)
	sent := bench.Push.Sent()
	if len(sent) != 2 {
		t.Fatalf("the owner was told %+v", sent)
	}
	if opened := withoutLink(); sent[0].Title != opened.Title || sent[0].Body != opened.Action {
		t.Errorf("the problem is told as %+v", sent[0])
	}
	if sent[1].Title != wording.Say("Solved") || sent[1].Body != over.Over {
		t.Errorf("the end is told as %+v", sent[1])
	}
}

func TestAProblemOfTheVersionBeforeIsToldInItsWords(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", withoutLink())
	bench.look(1)
	if _, err := bench.Dependencies.Database.Exec(t.Context(), "UPDATE problems SET title = 'Another title', told_level = 0"); err != nil {
		t.Fatal(err)
	}
	stored, err := bench.service.queries.ListProblems(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	texts := textsOf(stored[0])
	if texts.Title != wording.AsIs("Another title") || texts.Action != withoutLink().Action {
		t.Fatalf("the texts are %+v", texts)
	}
}

func TestProblemsAreListedInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", withoutLink())
	bench.look(1)
	for _, reader := range wording.Languages {
		listed, err := bench.service.list(wording.ForReader(t.Context(), reader), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := listed.Body.Items[0], withoutLink(); got.Title != want.Title.In(reader) || got.Action != want.Action.In(reader) {
			t.Errorf("language %d lists %+v", reader, got)
		}
	}
}
