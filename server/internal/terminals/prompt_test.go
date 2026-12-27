package terminals

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/until"
)

const command = "brew bundle install --file='/Users/me/Application Support/Brewfile'"

func (r *rig) openWith(typed string) (Terminal, *shell) {
	r.t.Helper()
	answer := r.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "typed": typed}, http.StatusCreated)
	return coretest.Decode[Terminal](r.t, answer), until.Received(r.t, r.shells)
}

func (s *shell) wantNoInput(t *testing.T) {
	t.Helper()
	select {
	case input := <-s.inputs:
		t.Fatalf("%q was typed", input.Data)
	case <-time.After(4 * quietPrompt):
	}
}

func TestACommandWaitsAtThePromptWithoutEnter(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	_, shell := rig.openWith(command)
	shell.wantNoInput(t)
	shell.mustPrint(t, "$ ")
	if got := string(shell.input(t).Data); got != command {
		t.Fatalf("%q was typed, want %q", got, command)
	}
	shell.wantNoInput(t)
}

func TestACommandDoesNotMixWithWhatSomebodyTypes(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.openWith(command)
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, "ls")
	if got := string(shell.input(t).Data); got != "ls" {
		t.Fatalf("%q was typed first", got)
	}
	shell.mustPrint(t, "$ ")
	shell.wantNoInput(t)
}

func TestAnAnswerOfTheScreenDoesNotStopACommand(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.openWith(command)
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, "\x1b[?62;22c")
	shell.input(t)
	shell.mustPrint(t, "$ ")
	if got := string(shell.input(t).Data); got != command {
		t.Fatalf("%q was typed, want %q", got, command)
	}
}

func TestOnlyOneLineIsTypedIntoAShell(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	for name, body := range map[string]map[string]any{
		"enter":              {"nodeId": nodeID, "typed": "id\r"},
		"a second line":      {"nodeId": nodeID, "typed": "id\nid"},
		"a line at the end":  {"nodeId": nodeID, "typed": "id\n"},
		"an escape sequence": {"nodeId": nodeID, "typed": "id\x1b[A"},
		"a next line of C1":  {"nodeId": nodeID, "typed": "id\u0085"},
		"a phone":            {"deviceId": "phone", "typed": "id"},
		"a session of tmux":  {"nodeId": nodeID, "typed": "id", "tmux": map[string]any{"sessionId": "$1"}},
		"too long":           {"nodeId": nodeID, "typed": strings.Repeat("a", 2001)},
	} {
		t.Run(name, func(t *testing.T) {
			rig.request(me, http.MethodPost, "/terminals", body, http.StatusUnprocessableEntity)
		})
	}
	if len(rig.shells) != 0 {
		t.Fatal("a shell was opened")
	}
}
