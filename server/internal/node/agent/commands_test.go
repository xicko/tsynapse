//go:build darwin || linux

package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) commandsIn(provider, folder string) ([]nodelink.AgentCommand, error) {
	var answer nodelink.AgentCommands
	err := b.call(nodelink.MethodAgentCommands, nodelink.AgentCommandsWanted{Provider: provider, Directory: folder}, &answer)
	return answer.Commands, err
}

func TestTheCommandsOfAnAgentInAFolder(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	app := b.computer.Folder("app")
	for provider, want := range map[string][]nodelink.AgentCommand{
		claudeName: {
			{Name: "compact", About: "Shorten the conversation", Insert: "/compact"},
			{Name: "only-app", Insert: "/only-app"},
			{Name: "review", About: "Look at the last change", Hint: "[branch]", Insert: "/review"},
		},
		codexName: {
			{Name: "compact", About: "Shorten the conversation to make room", Insert: "/compact"},
			{Name: "goal", About: "Work until a goal is reached", Hint: "[goal | pause | resume | clear]", Insert: "/goal"},
			{Name: "loop", About: "Repeat a prompt until you stop it", Hint: "[10m] <prompt>", Insert: "/loop"},
			{Name: "only-app", Insert: "$only-app"},
			{Name: "review", About: "Look at the last change", Insert: "$review"},
		},
	} {
		found, err := b.commandsIn(provider, app)
		if err != nil || !slices.Equal(found, want) {
			t.Errorf("%s offers %+v, %v", provider, found, err)
		}
	}
	if left, err := os.ReadDir(filepath.Join(b.computer.Home, ".claude")); err == nil && len(left) > 0 {
		t.Fatal("asking for the commands left a conversation behind")
	}
	if _, err := b.commandsIn(claudeName, b.computer.Home); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("another folder was asked: %v", err)
	}
	if _, err := b.commandsIn("other", app); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("an unknown agent was asked: %v", err)
	}
	if strings.Contains(b.log.String(), "only-app") {
		t.Fatal("the log names a command")
	}
}

func TestAnAgentWithoutAListOfCommands(t *testing.T) {
	t.Parallel()
	program, _ := countingProgram(t, "exit 1")
	b := startBench(t, func(executor *Executor) {
		executor.locate = func(context.Context, string) (string, error) { return program, nil }
	})
	for _, provider := range []string{claudeName, codexName} {
		if _, err := b.commandsIn(provider, b.computer.Folder("secret")); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Fatalf("%s: %v", provider, err)
		}
	}
	if strings.Contains(b.log.String(), "secret") {
		t.Fatal("the log names the folder")
	}
}

func TestOddCommandsAreLeftOut(t *testing.T) {
	t.Parallel()
	var many []nodelink.AgentCommand
	for number := range mostCommands + 10 {
		many = append(many, nodelink.AgentCommand{Name: fmt.Sprintf("command-%03d", number), About: strings.Repeat("é", commandAbout)})
	}
	if tidy := tidyCommands(many); len(tidy) != mostCommands || len(tidy[0].About) > commandAbout {
		t.Fatalf("%d commands are left", len(tidy))
	}
	odd := []nodelink.AgentCommand{{Name: ""}, {Name: "two words"}, {Name: "hid\u202eden"}, {Name: strings.Repeat("a", nameLimit+1)}, {Name: "fine", About: "a\u200bb"}, {Name: "fine"}}
	if tidy := tidyCommands(odd); len(tidy) != 1 || tidy[0].About != `a\u{200B}b` {
		t.Fatalf("left are %+v", tidy)
	}
}
