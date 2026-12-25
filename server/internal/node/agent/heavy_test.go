//go:build darwin || linux

package agent

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/heavy"
)

func TestAgentsAreToldHowToRunHeavyWork(t *testing.T) {
	t.Parallel()
	if told := (run{}).aboutHeavyWork(); told != "" {
		t.Errorf("without a queue an agent is told %q", told)
	}
	told := (run{queueProgram: "/opt/my apps/tsyn"}).aboutHeavyWork()
	for _, part := range []string{`"/opt/my apps/tsyn" heavy -- `, "one heavy piece of work at a time", "servers or watchers"} {
		if !strings.Contains(told, part) {
			t.Errorf("an agent is told %q, want %q in it", told, part)
		}
	}
	launched, err := claude{}.launch(run{sessionID: "id", program: "/bin/claude", policy: policyReadOnly, queueProgram: "/bin/tsyn", requests: newClaudeRequests(0, nil)})
	if err != nil {
		t.Fatal(err)
	}
	defer launched.close()
	if !strings.Contains(strings.Join(launched.arguments, " "), `"/bin/tsyn" heavy -- `) {
		t.Error("claude is not told about heavy work")
	}
}

func TestTheQueueOfHeavyWorkIsTold(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	b := newBench(t, agenttest.Install(t), func(executor *Executor) { executor.offerQueue(state) })
	if told := b.load().Heavy; len(told) != 0 {
		t.Fatalf("an empty queue is told as %+v", told)
	}
	sessionID := uuid.NewString()
	first, err := heavy.In(state).Wait(t.Context(), heavy.Work{SessionID: sessionID, Command: "make\ntest"}, func([]heavy.Work) {})
	if err != nil {
		t.Fatal(err)
	}
	told := b.load().Heavy
	if len(told) != 1 || !told[0].Runs || told[0].SessionID != sessionID || told[0].Command != "make test" || told[0].ForMillis > 60_000 {
		t.Errorf("the queue is told as %+v", told)
	}
	if err := first.End(); err != nil {
		t.Fatal(err)
	}
	second, err := heavy.In(state).Wait(t.Context(), heavy.Work{SessionID: "not one of ours", Command: "make"}, func([]heavy.Work) {})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.End() }()
	if told := b.load().Heavy; len(told) != 1 || told[0].SessionID != "" {
		t.Errorf("work outside of a session is told as %+v", told)
	}
}
