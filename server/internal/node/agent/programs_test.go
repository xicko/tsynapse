//go:build darwin || linux

package agent

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func placeProgram(t *testing.T, path, version string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := executabletest.WriteFile(path, []byte("#!/bin/sh\necho 'agent "+version+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

type renamed struct {
	provider

	as string
}

func (r renamed) name() string { return r.as }

func (renamed) account(context.Context, string) (accountFound, error) {
	return accountFound{}, nil
}

func (renamed) loginProblem(context.Context, string, string) (string, error) { return "", nil }

func (renamed) models(context.Context, string, string) (offered, error) { return offered{}, nil }

func searching(t *testing.T, settings config.Node) (executor *Executor, home string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", filepath.Join(home, "path")+":/usr/bin:/bin")
	return New(settings, slog.New(slog.DiscardHandler)), home
}

func TestAgentsAreFoundWhereTheirInstallersPutThem(t *testing.T) {
	home := t.TempDir()
	for system, places := range map[string][]string{
		"darwin":  {".nvm/versions/node/v24.1.0/bin", ".npm-global/bin", ".claude/local", "Library/pnpm"},
		"linux":   {".nvm/versions/node/v24.1.0/bin", ".npm-global/bin", ".claude/local", ".local/share/pnpm"},
		"windows": {"AppData/Roaming/npm", "scoop/shims", "AppData/Local/pnpm"},
	} {
		for _, place := range places {
			folder := filepath.Join(home, filepath.FromSlash(place))
			if err := os.MkdirAll(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(installFolders(home, system), folder) {
				t.Errorf("%s is not searched on %s", place, system)
			}
		}
	}
	if folders := installFolders("", "linux"); folders != nil {
		t.Fatalf("without a home folder %q is searched", folders)
	}
}

func TestTheNewestAgentIsUsed(t *testing.T) {
	executor, home := searching(t, config.Node{})
	name := "tsynapse-test-agent"
	placeProgram(t, filepath.Join(home, "path", name), "2.1.9")
	newest := placeProgram(t, filepath.Join(home, ".npm-global/bin", name), "2.1.12")
	placeProgram(t, filepath.Join(home, ".claude/local", name), "2.1.12-beta.1")
	if err := executabletest.WriteFile(filepath.Join(home, ".claude/local", "broken"), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if found, err := executor.findProgram(t.Context(), name); err != nil || found != newest {
		t.Fatalf("found %q, %v, want %q", found, err, newest)
	}
}

func TestVersionsAreComparedAsNumbers(t *testing.T) {
	t.Parallel()
	ordered := []string{"", "0.9.10", "0.45.0-alpha.3", "0.45.0", "0.100.0", "2.1.9", "2.1.10"}
	if !slices.IsSortedFunc(ordered, compareVersions) || compareVersions("2.1.10+build", "2.1.10") != 0 {
		t.Fatal("versions are not compared as numbers")
	}
}

func TestAPathThatWasSetByHandWins(t *testing.T) {
	executor, home := searching(t, config.Node{})
	placeProgram(t, filepath.Join(home, "path", claudeName), "9.9.9")
	chosen := placeProgram(t, filepath.Join(home, "elsewhere", "my-claude"), "1.0.0")
	executor.chosen[claudeName] = chosen
	if found, err := executor.findProgram(t.Context(), claudeName); err != nil || found != chosen {
		t.Fatalf("found %q, %v, want %q", found, err, chosen)
	}
	for _, wrong := range []string{filepath.Join(home, "missing"), "claude", home} {
		executor.chosen[claudeName] = wrong
		_, err := executor.findProgram(t.Context(), claudeName)
		if err == nil || errors.Is(err, errNotInstalled) || !strings.Contains(err.Error(), "TSYN_CLAUDE_PATH") {
			t.Fatalf("%q = %v", wrong, err)
		}
	}
}

func TestAWrongPathNamesItselfInTheList(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), nil)
	b.executor.chosen[claudeName] = filepath.Join(b.computer.Home, "gone")
	located := b.executor.locate
	b.executor.locate = func(ctx context.Context, name string) (string, error) {
		if name == claudeName {
			return b.executor.findProgram(ctx, name)
		}
		return located(ctx, name)
	}
	var answer nodelink.AgentProviders
	if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Providers) != 2 || !strings.Contains(answer.Providers[0].Problem, "TSYN_CLAUDE_PATH") || answer.Providers[1].Problem != "" {
		t.Fatalf("the list is %+v", answer.Providers)
	}
	err := b.call(nodelink.MethodAgentStart, b.request(claudeName, b.computer.Folder("app"), "say hi"), nil)
	if err == nil || !strings.Contains(err.Error(), "TSYN_CLAUDE_PATH") {
		t.Fatalf("starting it = %v", err)
	}
}

func TestAProgramThatIsInstalledLaterIsFound(t *testing.T) {
	executor, home := searching(t, config.Node{AgentRoots: []string{t.TempDir()}})
	executor.stateDirectory = filepath.Join(home, "state")
	executor.providers = []provider{renamed{as: "tsynapse-test-later"}}
	if err := executor.Available(t.Context()); !errors.Is(err, errNoAgent) {
		t.Fatalf("without a program = %v", err)
	}
	placeProgram(t, filepath.Join(home, ".npm-global/bin/tsynapse-test-later"), "1.0.0")
	if err := executor.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	executor.Close()
}

func TestAMissingFolderTurnsOffOnlyItself(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	disk := filepath.Join(t.TempDir(), "disk")
	b := newBench(t, computer, func(executor *Executor) { executor.wanted = []string{disk, computer.Root} })
	list := func() nodelink.AgentProviders {
		t.Helper()
		var answer nodelink.AgentProviders
		if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
			t.Fatal(err)
		}
		return answer
	}
	if answer := list(); !slices.Equal(answer.Roots, []string{computer.Root}) || !slices.Equal(answer.Missing, []string{disk}) {
		t.Fatalf("without the disk the list is %+v", answer)
	}
	if err := b.executor.Check(t.Context()); err != nil {
		t.Fatalf("a missing disk turns agents off: %v", err)
	}
	b.link()
	b.waitForState(b.start(b.request(claudeName, computer.Folder("app"), "say hi")), stateIdle)
	if err := os.MkdirAll(disk, 0o700); err != nil {
		t.Fatal(err)
	}
	b.waitForState(b.start(b.request(claudeName, disk, "say hi")), stateIdle)
	if answer := list(); len(answer.Roots) != 2 || len(answer.Missing) != 0 {
		t.Fatalf("with the disk the list is %+v", answer)
	}
}

func TestAnAgentThatNobodyLoggedInToSaysSo(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	b := newBench(t, computer, nil)
	problems := func() []string {
		t.Helper()
		var answer nodelink.AgentProviders
		if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
			t.Fatal(err)
		}
		var problems []string
		for _, provider := range answer.Providers {
			problems = append(problems, provider.Problem)
		}
		return problems
	}
	if found := problems(); !slices.Equal(found, []string{"", ""}) {
		t.Fatalf("agents with a login have the problems %q", found)
	}
	for _, name := range names {
		computer.LogOut(name)
	}
	if found := problems(); !slices.Equal(found, []string{"", ""}) {
		t.Fatalf("a login is checked each time, found %q", found)
	}
	b.executor.logins = newLogins()
	if found := problems(); !slices.Equal(found, []string{loginAdvice, loginAdvice}) {
		t.Fatalf("agents without a login have the problems %q", found)
	}
}

func TestAnOldClaudeIsNotAskedForItsLogin(t *testing.T) {
	t.Parallel()
	program := filepath.Join(t.TempDir(), "claude")
	record := program + ".asked"
	if err := executabletest.WriteFile(program, []byte("#!/bin/sh\necho asked > '"+record+"'\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for version, wantAsked := range map[string]bool{"2.1.40": false, "2.1.316": false, "2.1.317": true} {
		if problem, err := (claude{}).loginProblem(t.Context(), program, version); err != nil || problem != "" {
			t.Fatalf("version %s has the problem %q, %v", version, problem, err)
		}
		_, err := os.Stat(record)
		if (err == nil) != wantAsked {
			t.Fatalf("version %s was asked: %t, want %t", version, err == nil, wantAsked)
		}
		_ = os.Remove(record)
	}
}

func TestAnAgentSeesNoSecretOfTheNode(t *testing.T) {
	secrets := []string{"TSYN_HUB_URL", "tsyn_lower", "ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GITHUB_TOKEN", "SOMETHING_NEW"}
	for _, name := range secrets {
		t.Setenv(name, "a secret")
	}
	b := startBench(t, nil)
	for _, name := range names {
		id := b.start(b.request(name, b.computer.Folder("app"), "variables"))
		said := messagesOf(b.waitForState(id, stateIdle))
		if len(said) != 1 {
			t.Fatalf("%s said %q", name, said)
		}
		seen := strings.Fields(said[0])
		if !slices.Contains(seen, "HOME") {
			t.Fatalf("%s sees only %q", name, seen)
		}
		for _, secret := range secrets {
			if slices.Contains(seen, secret) {
				t.Errorf("%s sees %s", name, secret)
			}
		}
	}
}
