//go:build darwin || linux

package agent

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAnAgentStartsOnlyWhereItMay(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	outside := filepath.Join(b.computer.Home, "secret")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	inside := b.computer.Folder("app")
	for link, target := range map[string]string{"escape": outside, "parent": filepath.Dir(b.computer.Root), "alias": inside} {
		if err := os.Symlink(target, filepath.Join(b.computer.Root, link)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(b.computer.Root, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	refused := []string{
		outside, "/", b.computer.Root + "-other", "app", "", "../projects/app",
		filepath.Join(b.computer.Root, "escape"),
		filepath.Join(b.computer.Root, "parent"),
		filepath.Join(b.computer.Root, "parent", "home", "secret"),
		filepath.Join(b.computer.Root, "..", "home"),
		filepath.Join(b.computer.Root, "file"),
		filepath.Join(b.computer.Root, "missing"),
	}
	for _, directory := range refused {
		if err := b.call(nodelink.MethodAgentStart, b.request(claudeName, directory, "say hello"), nil); err == nil {
			t.Errorf("an agent started in %q", directory)
		}
	}
	for _, directory := range []string{b.computer.Root, inside, filepath.Join(b.computer.Root, "alias")} {
		id := b.start(b.request(claudeName, directory, "folder"))
		events := b.waitForState(id, stateIdle)
		want := directory
		if filepath.Base(directory) == "alias" {
			want = inside
		}
		if !slices.Contains(outline(events), "message "+want) {
			t.Errorf("the agent did not run in %s: %q", want, outline(events))
		}
	}
}

func TestBadStartRequestsAreRefused(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	tests := map[string]func(*nodelink.AgentStart){
		"session":  func(request *nodelink.AgentStart) { request.SessionID = "../../escape" },
		"run":      func(request *nodelink.AgentStart) { request.Run = 0 },
		"prompt":   func(request *nodelink.AgentStart) { request.Prompt = " \n" },
		"provider": func(request *nodelink.AgentStart) { request.Provider = "sh" },
		"policy":   func(request *nodelink.AgentStart) { request.ApprovalPolicy = "bypassPermissions" },
		"no policy": func(request *nodelink.AgentStart) {
			request.ApprovalPolicy = ""
		},
		"model": func(request *nodelink.AgentStart) { request.Model = "--dangerously-skip-permissions" },
	}
	for name, change := range tests {
		request := b.request(claudeName, folder, "say hello")
		change(&request)
		var refused *nodelink.Error
		if err := b.call(nodelink.MethodAgentStart, request, nil); !errors.As(err, &refused) || refused.Code != nodelink.CodeInvalid {
			t.Errorf("%s: start = %v", name, err)
		}
	}
	if entries, err := os.ReadDir(b.executor.stateDirectory); err != nil || len(entries) != 0 {
		t.Fatalf("refused requests left %v, %v", entries, err)
	}
}

func TestTheAgentGetsAMinimalEnvironment(t *testing.T) {
	computer := agenttest.Install(t)
	computer.Use()
	t.Setenv("TSYN_HUB_URL", "http://hub.example")
	t.Setenv("SSH_AUTH_SOCK", "/tmp/agent")
	t.Setenv("ANTHROPIC_API_KEY", "key")
	t.Setenv("LC_ALL", "C")
	allowed := []string{markerName, deskVariable, "CLAUDE_CODE_EMIT_SESSION_STATE_EVENTS", "PATH", "__CF_USER_TEXT_ENCODING"}
	for _, name := range names {
		b := newBench(t, computer, nil)
		b.link()
		id := b.start(b.request(name, computer.Folder("app"), "variables"))
		events := b.waitForState(id, stateIdle)
		index := slices.IndexFunc(events, func(event nodelink.AgentEvent) bool { return event.Kind == "message" })
		variables := strings.Fields(events[index].Text)
		if !slices.Contains(variables, "HOME") || !slices.Contains(variables, "LC_ALL") {
			t.Errorf("%s misses variables: %v", name, variables)
		}
		for _, variable := range variables {
			if !slices.Contains(allowed, variable) && !slices.Contains(passedVariables, variable) && !hasPassedPrefix(variable) {
				t.Errorf("%s received %s", name, variable)
			}
		}
	}
}

func TestTheNodeListsInstalledAgents(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) {
		locate := executor.locate
		executor.locate = func(name string) (string, error) {
			if name == codexName {
				return "", errors.New("not installed")
			}
			return locate(name)
		}
	})
	var answer nodelink.AgentProviders
	if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Providers) != 1 || answer.Providers[0] != (nodelink.AgentProvider{Name: claudeName, Version: agenttest.ClaudeVersion}) {
		t.Fatalf("providers = %+v", answer.Providers)
	}
	if !slices.Equal(answer.Roots, []string{b.computer.Root}) {
		t.Fatalf("roots = %v", answer.Roots)
	}
	var refused *nodelink.Error
	err := b.call(nodelink.MethodAgentStart, b.request(codexName, b.computer.Folder("app"), "say hello"), nil)
	if !errors.As(err, &refused) || refused.Code != nodelink.CodeNotFound {
		t.Fatalf("start = %v", err)
	}
}

func TestAgentsAreOffWithoutFolders(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	for _, roots := range [][]string{nil, {"", " "}, {"projects"}, {filepath.Join(computer.Root, "missing")}} {
		executor := New(config.Node{AgentRoots: roots}, nil)
		executor.locate = func(name string) (string, error) { return filepath.Join(computer.Programs, name), nil }
		executor.stateDirectory = t.TempDir()
		if err := executor.Available(t.Context()); err == nil {
			t.Errorf("agents are available with the folders %q", roots)
		}
	}
	executor := New(config.Node{AgentRoots: []string{computer.Root}}, nil)
	executor.locate = func(string) (string, error) { return "", errors.New("not installed") }
	if err := executor.Available(t.Context()); err == nil {
		t.Error("agents are available without a program")
	}
}

func TestTheNodeLimitsHowManyAgentsRun(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), nil)
	b.executor.mutex.Lock()
	for number := range sessionLimit {
		ended := newSession(strconv.Itoa(number), 1, nil, b.executor.hub, b.executor.timing, b.executor.logger)
		close(ended.done)
		b.executor.sessions[ended.id] = ended
	}
	b.executor.mutex.Unlock()
	var refused *nodelink.Error
	err := b.call(nodelink.MethodAgentStart, b.request(claudeName, b.computer.Folder("app"), "say hello"), nil)
	if !errors.As(err, &refused) || refused.Code != nodelink.CodeUnavailable {
		t.Fatalf("start = %v", err)
	}
	b.executor.mutex.Lock()
	clear(b.executor.sessions)
	b.executor.mutex.Unlock()
}
