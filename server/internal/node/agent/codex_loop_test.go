//go:build darwin || linux

package agent

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheFormsOfALoop(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]nodelink.AgentLoop{
		"/loop 10m look at the build":             {Prompt: "look at the build", EverySeconds: 600},
		"/loop 2H look\nat both":                  {Prompt: "look\nat both", EverySeconds: 7200},
		"/loop 90s look":                          {Prompt: "look", EverySeconds: 120},
		"/loop 0m look":                           {Prompt: "look", EverySeconds: 60},
		"/loop 99999d look":                       {Prompt: "look", EverySeconds: int64(nodelink.LongestLoopPause.Seconds())},
		"/loop look at the build every 5 minutes": {Prompt: "look at the build", EverySeconds: 300},
		"/loop look at the build every hour":      {Prompt: "look at the build", EverySeconds: 3600},
		"/loop look at every test":                {Prompt: "look at every test", EverySeconds: 600},
		"  /loop\nlook at the build":              {Prompt: "look at the build", EverySeconds: 600},
		"/loop 10m":                               {Prompt: "10m", EverySeconds: 600},
		"/loop":                                   {EverySeconds: 600},
	} {
		if loop, isLoop := (prompt{text: typed}).loop(); !isLoop || loop != want {
			t.Errorf("%q is %+v, want %+v", typed, loop, want)
		}
	}
	for _, typed := range []string{"/loops 10m look", "look at /loop", "/loop10m look", ""} {
		if _, isLoop := (prompt{text: typed}).loop(); isLoop {
			t.Errorf("%q counts as a loop", typed)
		}
	}
}

func TestCodexGetsThePromptOfALoop(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(codexName, b.computer.Folder("app"), "/loop 10m say ready"))
	b.waitForRests(id, 1)
	b.say(id, "/loop")
	b.waitForNote(id, loopUsage)
	b.waitForRests(id, 2)
	received := b.hub.received(id)
	if lines := outline(received); !slices.Contains(lines, "prompt /loop 10m say ready") || !slices.Contains(lines, "message ready") {
		t.Fatalf("the session shows %q", lines)
	}
	var loops []nodelink.AgentLoop
	for _, event := range received {
		if event.SetsLoop != nil {
			loops = append(loops, *event.SetsLoop)
		}
	}
	if want := []nodelink.AgentLoop{{Prompt: "say ready", EverySeconds: 600}}; !slices.Equal(loops, want) {
		t.Fatalf("the hub hears of the loops %+v, want %+v", loops, want)
	}
}

func TestClaudeKeepsItsOwnLoops(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "/loop 10m say ready"))
	b.waitForRests(id, 1)
	for _, event := range b.hub.received(id) {
		if event.SetsLoop != nil {
			t.Fatalf("the hub would repeat a loop of Claude Code too: %+v", event.SetsLoop)
		}
	}
}
