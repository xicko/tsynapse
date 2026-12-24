package agent

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func inLines(text ...string) string {
	return strings.Join(text, "\n")
}

func TestClaudeEditsBecomeChanges(t *testing.T) {
	t.Parallel()
	const patched = `{"filePath":"/work/a.go","structuredPatch":[{"oldStart":3,"oldLines":2,"newStart":3,"newLines":2,"lines":[" a","-b","+c"]},{"oldStart":9,"oldLines":1,"newStart":9,"newLines":0,"lines":["---","\\ No newline at end of file"]}]}`
	tests := map[string]struct {
		input, told, output string
		want                []nodelink.AgentChange
	}{
		"what claude says that it changed": {
			`{"file_path":"/work/a.go","old_string":"b","new_string":"c"}`, patched, "",
			[]nodelink.AgentChange{{Kind: kindChange, Path: "a.go", Added: 1, Removed: 2, Diff: inLines("@@ -3,2 +3,2 @@", " a", "-b", "+c", "@@ -9,1 +9,0 @@", "---", `\ No newline at end of file`)}},
		},
		"a new file": {
			`{"file_path":"/work/a.go","content":"x"}`, `{"type":"create","filePath":"/work/a.go","content":"one\n\ntwo\n","structuredPatch":[]}`, "",
			[]nodelink.AgentChange{{Kind: kindCreate, Path: "a.go", Added: 3, Diff: inLines("@@ -0,0 +1,3 @@", "+one", "+", "+two")}},
		},
		"an empty new file": {
			`{"file_path":"a.go","content":""}`, `{"type":"create","content":"","structuredPatch":[]}`, "",
			[]nodelink.AgentChange{{Kind: kindCreate, Path: "a.go"}},
		},
		"a helper that says nothing about it": {
			`{"file_path":"a.go","old_string":"1\n2\n3\n4\nold\n5","new_string":"1\n2\n3\n4\nnew\nnewer\n5"}`, ``, "updated",
			[]nodelink.AgentChange{{Kind: kindChange, Path: "a.go", Added: 2, Removed: 1, Diff: inLines("@@ @@", " 2", " 3", " 4", "-old", "+new", "+newer", " 5")}},
		},
		"several edits": {
			`{"file_path":"a.go","edits":[{"old_string":"a","new_string":"b"},{"old_string":"c\n","new_string":""}]}`, `"text"`, "updated",
			[]nodelink.AgentChange{{Kind: kindChange, Path: "a.go", Added: 1, Removed: 2, Diff: inLines("@@ @@", "-a", "+b", "@@ @@", "-c")}},
		},
		"a new file of a helper": {
			`{"file_path":"a.go","content":"one"}`, ``, "File created successfully at: a.go",
			[]nodelink.AgentChange{{Kind: kindCreate, Path: "a.go", Added: 1, Diff: inLines("@@ -0,0 +1,1 @@", "+one")}},
		},
		"a file whose earlier content nobody told":  {`{"file_path":"a.go","content":"one"}`, ``, "The file a.go has been updated", nil},
		"an edit in a number of places nobody told": {`{"file_path":"a.go","old_string":"a","new_string":"b","replace_all":true}`, ``, "updated", nil},
		"no path": {`{"content":"one"}`, ``, "File created", nil},
		"no text": {`[1]`, ``, "", nil},
	}
	for name, test := range tests {
		got := run{directory: "/work"}.claudeChanges(json.RawMessage(test.input), json.RawMessage(test.told), test.output)
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: changes = %+v, want %+v", name, got, test.want)
		}
	}
}

func TestARefusedEditChangesNothing(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	talk.receive([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"a","old_string":"b","new_string":"c"}}]}}`))
	talk.receive([]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"no","is_error":true}]}}`))
	if len(report.steps) != 2 || report.changes != nil {
		t.Fatalf("changes = %+v", report.changes)
	}
}

func TestTheChangeOfOneToolIsNotGivenToAnother(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	for _, id := range []string{"one", "two"} {
		talk.receive([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"Edit","input":{"file_path":"` + id + `","old_string":"b","new_string":"c"}}]}}`))
	}
	talk.receive([]byte(`{"type":"user","tool_use_result":{"filePath":"one","structuredPatch":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":0,"lines":["-only in one"]}]},"message":{"content":[` +
		`{"type":"tool_result","tool_use_id":"one","content":"fine"},{"type":"tool_result","tool_use_id":"two","content":"fine"}]}}`))
	for index, path := range []string{"one", "two"} {
		if len(report.changes) != 2 || report.changes[index].Path != path || report.changes[index].Diff != inLines("@@ @@", "-b", "+c") {
			t.Fatalf("changes = %+v", report.changes)
		}
	}
}

func TestCodexFilesBecomeChanges(t *testing.T) {
	t.Parallel()
	files := []codexFile{
		{Path: "/work/new.go", Kind: json.RawMessage(`{"type":"add"}`), Diff: "one\ntwo\n"},
		{Path: "/work/old.go", Kind: json.RawMessage(`"delete"`), Diff: "gone\n"},
		{Path: "/work/a.go", Kind: json.RawMessage(`{"type":"update","move_path":null}`), Diff: "--- a\n+++ b\n@@ -1 +1 @@\n-a\n+b\n"},
		{Path: "/work/b.go", Kind: json.RawMessage(`{"type":"update","move_path":"/work/c.go"}`), Diff: "@@ -1 +1 @@\n-a\n+b\n\n\nMoved to: /work/c.go"},
		{Path: "/work/shown.go", Kind: json.RawMessage(`{"type":"add"}`), Diff: "@@ -0,0 +1 @@\n+one\n"},
	}
	want := []nodelink.AgentChange{
		{Kind: kindCreate, Path: "new.go", Added: 2, Diff: inLines("@@ -0,0 +1,2 @@", "+one", "+two")},
		{Kind: kindDelete, Path: "old.go", Removed: 1, Diff: inLines("@@ -1,1 +0,0 @@", "-gone")},
		{Kind: kindChange, Path: "a.go", Added: 1, Removed: 1, Diff: inLines("@@ -1 +1 @@", "-a", "+b")},
		{Kind: kindMove, Path: "c.go", From: "b.go", Added: 1, Removed: 1, Diff: inLines("@@ -1 +1 @@", "-a", "+b")},
		{Kind: kindCreate, Path: "shown.go", Added: 1, Diff: inLines("@@ -0,0 +1 @@", "+one")},
	}
	if got := (run{directory: "/work"}).codexFileChanges(files); !slices.Equal(got, want) {
		t.Fatalf("changes = %+v, want %+v", got, want)
	}
}

func TestAChangeIsBoundedAndSaysWhatIsMissing(t *testing.T) {
	t.Parallel()
	content := strings.Repeat("0123456789\n", 5000)
	files := make([]codexFile, 0, mostChanges+5)
	for range mostChanges + 5 {
		files = append(files, codexFile{Path: "a", Kind: json.RawMessage(`"add"`), Diff: content})
	}
	changes := run{}.codexFileChanges(files)
	total := 0
	for index, change := range changes {
		total += len(change.Diff)
		shown := int64(0)
		if change.Diff != "" {
			shown = int64(strings.Count(change.Diff, "\n")) + 1
		}
		if len(change.Diff) > diffLimit || change.Added != 5000 || shown+change.Omitted != 5001 {
			t.Fatalf("change %d shows %d lines, leaves out %d and counts %d", index, shown, change.Omitted, change.Added)
		}
	}
	if len(changes) != mostChanges || total > diffsLimit {
		t.Fatalf("%d changes have %d bytes", len(changes), total)
	}
	long, omitted := boundedDiff([]string{"+" + strings.Repeat("é", diffLineLimit), "+next"}, diffLimit)
	first, rest, _ := strings.Cut(long, "\n")
	if omitted != 0 || rest != "+next" || !strings.HasSuffix(first, "é … 501 more characters") {
		t.Fatalf("a long line became %q", long)
	}
}
