//go:build darwin || linux

package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func countingProgram(t *testing.T, answer string) (program string, runs func() int) {
	t.Helper()
	folder := t.TempDir()
	program = filepath.Join(folder, "agent")
	record := filepath.Join(folder, "runs")
	script := "#!/bin/sh\necho run >> '" + record + "'\nsleep 0.3\n" + answer + "\n"
	if err := executabletest.WriteFile(program, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return program, func() int {
		content, err := os.ReadFile(record)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(content), "run")
	}
}

func TestManyRequestsAskAProgramOnceForItsVersion(t *testing.T) {
	t.Parallel()
	program, runs := countingProgram(t, "echo 'agent 1.2.3'")
	known := newVersions()
	given, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := known.of(given, program); err == nil {
		t.Fatal("a request that ended got an answer")
	}
	var group sync.WaitGroup
	for range 50 {
		group.Go(func() {
			if version, err := known.of(t.Context(), program); err != nil || version != "1.2.3" {
				t.Errorf("version = %q, %v", version, err)
			}
		})
	}
	group.Wait()
	if count := runs(); count != 1 {
		t.Fatalf("the program ran %d times", count)
	}
	known.checks[program].started = time.Now().Add(-versionLifetime)
	if _, err := known.of(t.Context(), program); err != nil || runs() != 2 {
		t.Fatalf("an old version was not checked again: %v", err)
	}
}

func TestListingAgentsDoesNotStartAProgramEachTime(t *testing.T) {
	t.Parallel()
	program, runs := countingProgram(t, "echo 'agent 1.2.3'")
	b := newBench(t, agenttest.Install(t), func(executor *Executor) {
		executor.locate = func(context.Context, string) (string, error) { return program, nil }
	})
	var group sync.WaitGroup
	for range 30 {
		group.Go(func() {
			var answer nodelink.AgentProviders
			if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil || len(answer.Providers) != len(names) {
				t.Errorf("providers = %+v, %v", answer, err)
			}
		})
	}
	group.Wait()
	if count := runs(); count != 4 {
		t.Fatalf("the program ran %d times, want once each for its version, its login, its models and its efforts", count)
	}
}

func TestAFailedVersionCheckIsRepeatedSoon(t *testing.T) {
	t.Parallel()
	program, runs := countingProgram(t, "exit 1")
	known := newVersions()
	for range 3 {
		if _, err := known.of(t.Context(), program); err == nil {
			t.Fatal("a broken program told its version")
		}
	}
	if count := runs(); count != 1 {
		t.Fatalf("the program ran %d times", count)
	}
	known.checks[program].started = time.Now().Add(-failureLifetime)
	if _, err := known.of(t.Context(), program); err == nil || runs() != 2 {
		t.Fatal("a failed check was not repeated")
	}
}
