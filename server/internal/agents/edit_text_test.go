package agents

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const editedText = "old_string: one\nnew_string: two"

func editBegins(call string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Kind: "tool", Tool: "Edit", Detail: "file_path: /work/a.go\n" + editedText, Call: call, Action: "edit", About: "a.go"}
}

func editEnds(call string, diffs ...string) nodelink.AgentEvent {
	ended := nodelink.AgentEvent{Kind: "result", Tool: "Edit", Text: "updated", Call: call, Action: "edit", About: "a.go"}
	for _, diff := range diffs {
		ended.Changes = append(ended.Changes, nodelink.AgentChange{Kind: "change", Path: "a.go", Added: 1, Removed: 1, Diff: diff})
	}
	return ended
}

func TestTheTextOfAnEditIsStoredOnce(t *testing.T) {
	t.Parallel()
	const diff = "@@ -1,1 +1,1 @@\n-one\n+two"
	of := func(id string, event nodelink.AgentEvent) nodelink.AgentEvent {
		event.HelperID = id
		return event
	}
	for name, test := range map[string]struct {
		sent [][]nodelink.AgentEvent
		want []bool
	}{
		"in one batch":              {sent: [][]nodelink.AgentEvent{{editBegins("t1"), editEnds("t1", diff)}}, want: []bool{false}},
		"in two batches":            {sent: [][]nodelink.AgentEvent{{editBegins("t1")}, {editEnds("t1", diff)}}, want: []bool{false}},
		"next to another":           {sent: [][]nodelink.AgentEvent{{editBegins("t1"), editBegins("t2")}, {editEnds("t2", diff)}}, want: []bool{true, false}},
		"with a name used twice":    {sent: [][]nodelink.AgentEvent{{editBegins("t1")}, {editBegins("t1")}, {editEnds("t1", diff)}}, want: []bool{true, false}},
		"refused":                   {sent: [][]nodelink.AgentEvent{{editBegins("t1")}, {editEnds("t1")}}, want: []bool{true}},
		"with a part left out":      {sent: [][]nodelink.AgentEvent{{editBegins("t1")}, {editEnds("t1", diff, "")}}, want: []bool{true}},
		"from a node of before":     {sent: [][]nodelink.AgentEvent{{editBegins("")}, {editEnds("", diff)}}, want: []bool{true}},
		"with a result that is odd": {sent: [][]nodelink.AgentEvent{{editBegins("t1")}, {editEnds("t9", diff)}}, want: []bool{true}},
	} {
		check := func(t *testing.T, events []AgentEvent) {
			t.Helper()
			var kept []bool
			for _, event := range events {
				if event.Kind != kindTool {
					continue
				}
				if !strings.HasPrefix(event.Detail, "file_path: /work/a.go") {
					t.Errorf("the step says %q", event.Detail)
				}
				kept = append(kept, strings.HasSuffix(event.Detail, editedText))
			}
			if fmt.Sprint(kept) != fmt.Sprint(test.want) {
				t.Errorf("the steps keep their text: %v, want %v", kept, test.want)
			}
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			told := b.withHelpers()
			for _, batch := range test.sent {
				told.send(batch...)
			}
			check(t, b.events(told.id))
		})
		t.Run(name+" by a helper", func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			told := b.withHelpers()
			told.send(helperBegins("a"))
			for _, batch := range test.sent {
				var sent []nodelink.AgentEvent
				for _, event := range batch {
					sent = append(sent, of("a", event))
				}
				told.send(sent...)
			}
			id := b.helpersAfter(told.id, 0)[0].ID
			check(t, b.helperEvents(told.id, id))
			var counted, size int64
			if err := b.fixture.Dependencies.Database.QueryRow(t.Context(),
				"SELECT size, (SELECT sum(octet_length(body) + octet_length(detail) + octet_length(about)) FROM agent_helper_events) FROM agent_helpers").Scan(&counted, &size); err != nil {
				t.Fatal(err)
			}
			if changes := counted - size; changes < 0 || changes > 500 {
				t.Errorf("the helper counts %d bytes, and its texts have %d", counted, size)
			}
		})
	}
}

func TestAnEditTakesLittleMoreRoomThanItsText(t *testing.T) {
	t.Parallel()
	const (
		edits     = 1000
		atOnce    = 50
		lines     = 50
		mostBytes = 1900
	)
	b := newBench(t)
	told := b.withHelpers()
	random := rand.New(rand.NewPCG(1, 2))
	made := func() string {
		var text []string
		for range lines {
			text = append(text, fmt.Sprintf("%x", random.Uint64()))
		}
		return strings.Join(text, "\n")
	}
	length := 0
	for first := 0; first < edits; first += atOnce {
		var begun, ended []nodelink.AgentEvent
		for number := first; number < first+atOnce; number++ {
			call, text := fmt.Sprintf("toolu_%020d", number), made()
			length += len(text)
			begin, end := editBegins(call), editEnds(call, "@@ -1,0 +1,50 @@\n+"+strings.ReplaceAll(text, "\n", "\n+"))
			begin.Detail = "file_path: /work/a.go\nold_string: \nnew_string: " + text
			begun, ended = append(begun, begin), append(ended, end)
		}
		told.send(begun...)
		told.send(ended...)
	}
	database := b.fixture.Dependencies.Database
	if _, err := database.Exec(t.Context(), `
		CREATE TABLE only_live_rows (LIKE agent_events INCLUDING ALL);
		INSERT INTO only_live_rows SELECT * FROM agent_events;
		REINDEX TABLE only_live_rows`); err != nil {
		t.Fatal(err)
	}
	var size int64
	if err := database.QueryRow(t.Context(), "SELECT pg_total_relation_size('only_live_rows')").Scan(&size); err != nil {
		t.Fatal(err)
	}
	each := size / edits
	t.Logf("%d edits with %d bytes of text take %d bytes with their indexes, %d each", edits, length, size, each)
	if each > mostBytes {
		t.Fatalf("an edit with %d bytes of text takes %d bytes, want at most %d", length/edits, each, mostBytes)
	}
}
