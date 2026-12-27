package update

import (
	"bytes"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type doing func() string

func (d doing) Holds() string { return d() }
func (d doing) Rest() string  { return d() }

func TestANewProgramReportsAndLeavesWhenNothingRuns(t *testing.T) {
	t.Parallel()
	var said bytes.Buffer
	apprentice := NewApprentice(&said, Pace{Look: time.Millisecond})
	for range 2 {
		apprentice.Linked(nodelink.HubRelease{Version: "another"})
		apprentice.Unlinked()
	}
	if want := "linked\nunlinked\nlinked\nunlinked\n"; said.String() != want {
		t.Fatalf("said %q, want %q", said.String(), want)
	}
	if now := apprentice.Update(); now.State != nodelink.UpdateRunning {
		t.Fatalf("the update is %+v", now)
	}

	input, parent := io.Pipe()
	listened := make(chan struct{})
	go func() {
		defer close(listened)
		apprentice.Listen(input)
	}()
	var asked atomic.Int32
	left := make(chan bool, 1)
	go func() {
		left <- apprentice.Care(t.Context(), doing(func() string {
			if asked.Add(1) < 3 {
				return "an agent is open"
			}
			return ""
		}))
	}()
	if _, err := io.WriteString(parent, "something\n"); err != nil {
		t.Fatal(err)
	}
	if asked.Load() != 0 {
		t.Fatal("the new program wants to leave before it may")
	}
	if _, err := io.WriteString(parent, "leave\nleave\n"); err != nil {
		t.Fatal(err)
	}
	if !until.Received(t, left) || asked.Load() != 3 {
		t.Fatalf("the new program asked %d times", asked.Load())
	}
	if now := apprentice.Update(); now.State != nodelink.UpdateNone {
		t.Fatalf("the update is %+v", now)
	}
	if err := parent.Close(); err != nil {
		t.Fatal(err)
	}
	until.Received(t, listened)
}

func TestTheReasonIsTakenFromTheLastWords(t *testing.T) {
	t.Parallel()
	for said, want := range map[string]string{
		"":                                   "",
		"tsyn: no room\n":                    "no room",
		"a\nb\n\n":                           "b",
		"panic: broken\n\ngoroutine 1\nmain": "panic: broken",
	} {
		words := &lastWords{}
		if _, err := words.Write([]byte(said)); err != nil {
			t.Fatal(err)
		}
		if got := words.text(); got != want {
			t.Errorf("%q gives %q, want %q", said, got, want)
		}
	}
	words := &lastWords{}
	for range 100 {
		_, _ = words.Write(bytes.Repeat([]byte("x"), 1000))
	}
	if len(words.first) > longestWords || len(words.last) > longestWords || len([]rune(words.text())) > longestReason {
		t.Fatalf("%d and %d bytes are kept", len(words.first), len(words.last))
	}
}
