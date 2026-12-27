package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestATextIsCopiedAndPastedInATerminal(t *testing.T) {
	hub, _ := startHub(t, hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir()))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	t.Setenv("TSYN_HUB_URL", hub)
	runs := func(input string, arguments ...string) (string, string) {
		t.Helper()
		var output bytes.Buffer
		if err := run(t.Context(), arguments, strings.NewReader(input), &output); err != nil {
			return output.String(), err.Error()
		}
		return output.String(), ""
	}
	for _, command := range [][]string{{"copy", "hello"}, {"paste"}} {
		if output, problem := runs("", command...); output != "" || !strings.Contains(problem, "is off") {
			t.Fatalf("%v gives %q, %q while the clipboard is off", command, output, problem)
		}
	}
	call(t, "PATCH", hub+"/api/v1/settings", `{"clipboardShared":true}`, map[string]string{"Content-Type": "application/json"})
	for _, step := range []struct {
		input     string
		arguments []string
		output    string
		problem   string
	}{
		{"", []string{"paste"}, "", "nothing was copied in the last day"},
		{"", []string{"copy", "See", "you"}, "", ""},
		{"", []string{"paste"}, "See you", ""},
		{"two\nlines\n", []string{"copy"}, "", ""},
		{"", []string{"paste"}, "two\nlines\n", ""},
		{"482913\n", []string{"copy"}, "", "this looks like a one-time code. It was not sent. --secret sends it"},
		{"", []string{"copy"}, "", "there is no text to share"},
		{"caf\xe9 au lait", []string{"copy"}, "", errOtherLetters.Error()},
		{strings.Repeat("a word ", 20000), []string{"copy"}, "", "only a text of up to 100 KB can be shared. \"tsyn send\" takes files of any size"},
		{"", []string{"paste"}, "two\nlines\n", ""},
		{"482913\n", []string{"copy", "--secret"}, "", ""},
		{"", []string{"paste"}, "482913\n", ""},
	} {
		if output, problem := runs(step.input, step.arguments...); output != step.output || problem != step.problem {
			t.Fatalf("%v gives %q, %q, want %q, %q", step.arguments, output, problem, step.output, step.problem)
		}
	}
}
