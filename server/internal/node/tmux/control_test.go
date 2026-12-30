package tmux

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/printed"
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

type endless struct{ text string }

func (w endless) Read(into []byte) (int, error) {
	read := 0
	for read+len(w.text) <= len(into) {
		read += copy(into[read:], w.text)
	}
	return read, nil
}

func TestAnAnswerOfTmuxWithoutAnEndIsNotKept(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{"one line": "x", "many lines": "line\n", "empty lines": "\n"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client := &control{lines: bufio.NewReader(io.MultiReader(strings.NewReader("%begin 1 2 1\n"), endless{text}))}
			if answer, err := client.answer(); !errors.Is(err, printed.ErrTooMuch) || answer != nil {
				t.Fatalf("the answer has %d lines, %v", len(answer), err)
			}
		})
	}
}
