//go:build unix

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/until"
)

type toldMessages struct {
	Items []struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	} `json:"items"`
}

func TestAnAgentInTmuxTellsTheHub(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("there is no tmux here")
	}
	settings := hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir())
	settings.ProgramsDir = programsWithThisOne(t)
	address, _ := startHub(t, settings)
	laptop := prepareComputer(t, address)
	laptop.install(t, "--capabilities wake,terminal")
	if output, err := laptop.run(t, `for name in claude codex; do printf '#!/bin/sh\n' > "$HOME/.local/bin/$name"; chmod +x "$HOME/.local/bin/$name"; done; "$HOME/.local/bin/tsyn" watch-agents on`); err != nil || !strings.Contains(output, codexAsks) {
		t.Fatalf("%v:\n%s", err, output)
	}
	written, err := laptop.run(t, `cat "$HOME/.claude/settings.json"`)
	if err != nil {
		t.Fatal(err)
	}
	var known struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(written), &known); err != nil || len(known.Hooks["Notification"]) != 1 {
		t.Fatalf("%v in %s", err, written)
	}
	hook := known.Hooks["Notification"][0].Hooks[0]
	call := `"` + hook.Command + `" ` + strings.Join(hook.Args, " ")
	socket := filepath.Join(t.TempDir(), "tmux")
	event := func(fields string) {
		t.Helper()
		said := filepath.Join(t.TempDir(), "event.json")
		if err := os.WriteFile(said, []byte(`{"session_id":"0a1b2c3d-0000-4000-8000-000000000001","cwd":"/home/me/shop","transcript_path":"`+said+`",`+fields+`}`), 0o600); err != nil {
			t.Fatal(err)
		}
		command := `env -u AGENT_SESSION_ID ` + tmux + ` -S ` + socket + ` new-session -d "printf '\033]2;✳ Fix the cart\007'; until ` + tmux + ` display-message -p '#{pane_title}' | grep -q cart; do sleep 0.1; done; ` + strings.ReplaceAll(call, `"`, `\"`) + ` < ` + said + `; sleep 20"`
		if output, err := laptop.run(t, command); err != nil {
			t.Fatalf("%v:\n%s", err, output)
		}
	}
	t.Cleanup(func() { _ = exec.CommandContext(context.Background(), tmux, "-S", socket, "kill-server").Run() })
	told := func() string {
		var list toldMessages
		if err := json.Unmarshal(call200(t, laptop.hub+"/api/v1/announcements"), &list); err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, one := range list.Items {
			lines = append(lines, one.Title+": "+one.Body)
		}
		return strings.Join(lines, "\n")
	}
	event(`"hook_event_name":"Notification","notification_type":"permission_prompt"`)
	until.True(t, "the hub tells that the agent waits", func() bool { return strings.Contains(told(), "Fix the cart: Claude Code on ") })
	event(`"hook_event_name":"UserPromptSubmit"`)
	until.Equal(t, "what the hub still tells", "", told)
	event(`"hook_event_name":"Notification","notification_type":"permission_prompt"`)
	until.True(t, "the hub tells that the agent waits again", func() bool { return strings.Contains(told(), "waits for your answer") })
	if output, err := laptop.run(t, tmux+` -S `+socket+` kill-server`); err != nil {
		t.Fatalf("%v:\n%s", err, output)
	}
	until.Equal(t, "what the hub still tells", "", told)
	if output, err := laptop.run(t, `"$HOME/.local/bin/tsyn" uninstall --when-busy end && cat "$HOME/.claude/settings.json" "$HOME/.codex/hooks.json"`); err != nil || strings.Contains(output, "agent-hook") {
		t.Fatalf("%v, and the hooks after the removal are\n%s", err, output)
	}
}

func call200(t *testing.T, address string) []byte {
	t.Helper()
	return call(t, http.MethodGet, address, "", nil)
}
