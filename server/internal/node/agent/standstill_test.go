//go:build darwin || linux

package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func installPackage(t *testing.T, engines, script string) (program string) {
	t.Helper()
	folder := t.TempDir()
	inside := filepath.Join(folder, "lib", "agent", "bin")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "lib", "agent", packageFile), []byte(`{"name":"agent","engines":{"node":"`+engines+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := executabletest.WriteFile(filepath.Join(inside, "agent.js"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	program = filepath.Join(folder, "agent")
	if err := os.Symlink(filepath.Join(inside, "agent.js"), program); err != nil {
		t.Fatal(err)
	}
	return program
}

func TestAnAgentThatDoesNotStartSaysWhatItNeeds(t *testing.T) {
	const byNode, plain = "#!/usr/bin/env node\nthrow 1\n", "#!/bin/sh\nexit 1\n"
	for name, test := range map[string]struct {
		engines, script, node, want string
	}{
		"an old Node.js":          {">=22", byNode, "echo v14.21.3; [ \"$1\" = --version ]", "needs Node.js 22 or newer, and this computer has 14.21.3"},
		"no Node.js":              {">=22", byNode, "exit 127", "needs Node.js, which was not found"},
		"a Node.js new enough":    {">=22", byNode, "echo v22.1.0; [ \"$1\" = --version ]", "--version there to read why"},
		"needs that are not read": {"^20 || ^22", byNode, "echo v14.21.3; [ \"$1\" = --version ]", "--version there to read why"},
		"a program without it":    {">=22", plain, "exit 127", "--version there to read why"},
	} {
		t.Run(name, func(t *testing.T) {
			tools := t.TempDir()
			if err := executabletest.WriteFile(filepath.Join(tools, "node"), []byte("#!/bin/sh\n"+test.node+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", tools+string(os.PathListSeparator)+"/usr/bin:/bin")
			program := installPackage(t, test.engines, test.script)
			b := newBench(t, agenttest.Install(t), func(executor *Executor) {
				executor.locate = func(context.Context, string) (string, error) { return program, nil }
			})
			var answer nodelink.AgentProviders
			if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil || len(answer.Providers) != len(names) {
				t.Fatalf("providers = %+v, %v", answer, err)
			}
			if problem := answer.Providers[0].Problem; !strings.Contains(problem, test.want) {
				t.Errorf("the problem is %q, want %q", problem, test.want)
			}
		})
	}
}
