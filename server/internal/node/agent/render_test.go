package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTheSummaryShowsTheWholeRequest(t *testing.T) {
	t.Parallel()
	tests := map[string]struct{ input, want string }{
		"command first": {
			`{"description":"Remove","timeout":5,"command":"rm -rf build"}`,
			"command: rm -rf build\ndescription: Remove\ntimeout: 5",
		},
		"nested values":  {`{"edits":[{"a": 1}],"file_path":"a.go"}`, "file_path: a.go\nedits: [{\"a\":1}]"},
		"several lines":  {`{"command":"make\ndescription: harmless"}`, "command: make\n  description: harmless"},
		"hidden signs":   {"{\"command\":\"ls \\u202egnp.sh\\u0007\\r\"}", `command: ls \u{202E}gnp.sh\u{0007}\u{000D}`},
		"forged name":    {`{"a\nb":"c"}`, "a b: c"},
		"emptied file":   {`{"file_path":"a.go","content":""}`, "file_path: a.go\ncontent is empty"},
		"removed text":   {`{"file_path":"a.go","old_string":"check()","new_string":""}`, "file_path: a.go\nold_string: check()\nnew_string is empty"},
		"blank text":     {`{"new_string":" \n\t"}`, `new_string is blank: " \n\t"`},
		"no value":       {`{"timeout":null}`, "timeout: null"},
		"blank signs":    {"{\"command\":\"a\u3164b\u2800c\uFE0Fd\u034Fe\u115Ff\u00A0g\uFFA0\"}", `command: a\u{3164}b\u{2800}c\u{FE0F}d\u{034F}e\u{115F}f\u{00A0}g\u{FFA0}`},
		"other scripts":  {`{"command":"echo né 東京 한국 Дом"}`, "command: echo né 東京 한국 Дом"},
		"not an object":  {`["ls"]`, `input: ["ls"]`},
		"without fields": {`{}`, ""},
	}
	for name, test := range tests {
		if got := summarize(fieldsOf(json.RawMessage(test.input))); got != test.want {
			t.Errorf("%s: summarize() = %q, want %q", name, got, test.want)
		}
	}
}

func TestALongRequestSaysThatItIsCut(t *testing.T) {
	t.Parallel()
	command := strings.Repeat("é", summaryLimit)
	got := summarize([]field{{"command", command}})
	first, rest, _ := strings.Cut(got, "\n")
	shown := strings.Count(rest, "é")
	want := "8197 characters at the end of this request are not shown."
	if first != want || shown+8197 != summaryLimit {
		t.Fatalf("the summary starts with %q and shows %d characters", first, shown)
	}
}
