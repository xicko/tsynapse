package tmux

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestAPauseIsNotLostWhileAnAnswerIsAwaited(t *testing.T) {
	t.Parallel()
	client := &control{lines: bufio.NewReader(strings.NewReader(
		"%extended-output %7 0 : old\n%pause %7\n%begin 1 2 1\nanswer\n%end 1 2 1\n%begin 1 3 1\n%end 1 3 1\n%extended-output %7 0 : new\n"))}
	printed, err := client.answer()
	if err != nil || len(printed) != 1 || string(printed[0]) != "answer" {
		t.Fatalf("answer = %q, %v", printed, err)
	}
	var behind fellBehindError
	if output, err := client.output(); !errors.As(err, &behind) || behind.pane != "%7" {
		t.Fatalf("output = %q, %v, want pane %%7 to be behind", output, err)
	}
	client.paused = ""
	if output, err := client.output(); err != nil || string(output) != "new" {
		t.Fatalf("output = %q, %v, want the new one", output, err)
	}
}
