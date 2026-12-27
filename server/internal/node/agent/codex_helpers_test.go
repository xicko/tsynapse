package agent

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	codexSpawn = `{"method":"item/completed","params":{"threadId":"thr","item":{"type":"collabAgentToolCall","id":"s1","tool":"spawnAgent","status":"completed","senderThreadId":"thr","receiverThreadIds":["kid"],"prompt":"Read package.json.\nReport it.","agentsStates":{"kid":{"status":"pendingInit","message":null}}}}}`
	kidStarts  = `{"method":"turn/started","params":{"threadId":"kid","turn":{"id":"k1","status":"inProgress"}}}`
	kidRuns    = `{"method":"item/started","params":{"threadId":"kid","item":{"type":"commandExecution","id":"c1","command":"cat package.json","cwd":"/work","status":"inProgress"}}}`
	kidRan     = `{"method":"item/completed","params":{"threadId":"kid","item":{"type":"commandExecution","id":"c1","command":"cat package.json","cwd":"/work","status":"completed","aggregatedOutput":"{}"}}}`
	kidSays    = `{"method":"item/completed","params":{"threadId":"kid","item":{"type":"agentMessage","id":"m1","text":"It is empty."}}}`
	kidEnds    = `{"method":"turn/completed","params":{"threadId":"kid","turn":{"id":"k1","status":"completed"}}}`

	kidBegan = "tool helper "
)

func converseWithTeam(t *testing.T) *codexBench {
	t.Helper()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	if err := b.talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	b.open()
	b.receive(`{"id":3,"result":{"turn":{"id":"t1","status":"inProgress"}}}`)
	b.report.noted = nil
	return b
}

func TestAHelperOfCodexKeepsItsStepsToItself(t *testing.T) {
	t.Parallel()
	b := converseWithTeam(t)
	b.receive(strings.Replace(codexSpawn, `item/completed`, `item/started`, 1), codexSpawn, kidStarts, kidRuns, kidRan, kidSays, kidEnds)
	wantNoted(t, b.report, kidBegan, "tool command command: cat package.json\nfolder: /work", "result command {}", "helper kid says It is empty.",
		"helper kid finished", "result helper ")
	starts := b.report.steps[0]
	if starts.starts.ID != "kid" || starts.starts.Task != "Read package.json.\nReport it." || starts.starts.Description != "Read package.json. …" || starts.action != actionTask || starts.helper != "" {
		t.Errorf("the helper begins with %+v", starts)
	}
	if step := b.report.steps[1]; step.helper != "kid" {
		t.Errorf("its step is %+v", step)
	}
	b.receive(
		`{"method":"item/completed","params":{"threadId":"thr","item":{"type":"collabAgentToolCall","id":"w1","tool":"wait","status":"completed","receiverThreadIds":["kid"],"agentsStates":{"kid":{"status":"completed","message":"It is empty."}}}}}`,
		`{"method":"item/completed","params":{"threadId":"thr","item":{"type":"collabAgentToolCall","id":"i1","tool":"sendInput","status":"completed","receiverThreadIds":["kid"],"prompt":"Look again"}}}`,
		kidStarts,
		`{"method":"turn/completed","params":{"threadId":"kid","turn":{"id":"k2","status":"failed","error":{"message":"no room"}}}}`,
	)
	wantNoted(t, b.report, "helper kid working description=Read package.json. … task=Look again", "helper kid failed reason=no room")
}

func TestTheNewerHelpersOfCodexAreShownToo(t *testing.T) {
	t.Parallel()
	b := converseWithTeam(t)
	activity := func(id, kind, thread, path string) string {
		return `{"method":"item/completed","params":{"threadId":"` + thread + `","item":{"type":"subAgentActivity","id":"` + id + `","kind":"` + kind + `","agentThreadId":"` + path[strings.LastIndex(path, "/")+1:] + `","agentPath":"` + path + `"}}}`
	}
	b.receive(activity("s1", "started", "thr", "/root/read_it"), activity("s2", "started", "read_it", "/root/read_it/count"),
		activity("subagent-completed-1", "completed", "read_it", "/root/read_it/count"), activity("subagent-completed-2", "interrupted", "thr", "/root/read_it"))
	wantNoted(t, b.report, kidBegan, kidBegan, "helper count finished", "result helper ", "helper read_it stopped", "result helper  failed")
	if first := b.report.steps[0]; first.starts.Description != "read it" || first.helper != "" {
		t.Errorf("the helper begins with %+v", first)
	}
	if second := b.report.steps[1]; second.helper != "read_it" || second.starts.ID != "count" {
		t.Errorf("its own helper begins with %+v", second)
	}
}

func TestAHelperOfCodexThatWorksOnKeepsTheProgram(t *testing.T) {
	t.Parallel()
	b := converseWithTeam(t)
	b.receive(codexSpawn, kidRuns, `{"method":"turn/completed","params":{"threadId":"thr","turn":{"id":"t1","status":"completed"}}}`)
	wantNoted(t, b.report, kidBegan, "tool command command: cat package.json\nfolder: /work", "behind 1", "idle")
	b.receive(kidEnds)
	wantNoted(t, b.report, "helper kid finished", "result helper ", "behind 0")
}

func TestAThreadNobodyStartedSaysNothing(t *testing.T) {
	t.Parallel()
	b := converseWithTeam(t)
	b.receive(kidStarts, kidRuns, kidRan, kidSays, kidEnds, `{"method":"error","params":{"threadId":"kid","error":{"message":"broken"}}}`)
	wantNoted(t, b.report)
}

func TestAHelperOfCodexThatNeverBegan(t *testing.T) {
	t.Parallel()
	b := converseWithTeam(t)
	b.receive(strings.NewReplacer(`"status":"completed"`, `"status":"failed"`, `["kid"]`, `[]`, `"agentsStates":{"kid":{"status":"pendingInit","message":null}}`, `"agentsStates":{}`).Replace(codexSpawn))
	wantNoted(t, b.report, kidBegan, "result helper failed failed")
}

func TestARequestOfCodexSaysWhichHelperAsks(t *testing.T) {
	t.Parallel()
	b := converseWithTeam(t)
	b.receive(codexSpawn, kidStarts)
	for thread, want := range map[string]string{"kid": "Read package.json. …", "thr": ""} {
		b.receive(`{"id":` + map[string]string{"kid": "71", "thr": "72"}[thread] + `,"method":"item/commandExecution/requestApproval","params":{"threadId":"` + thread + `","turnId":"k1","itemId":"c1","command":"make"}}`)
		if got := until.Received(t, b.asked); got != "command|command: make" {
			t.Errorf("the request is %q", got)
		}
		if got := until.Received(t, b.helpers); got != want {
			t.Errorf("%s: the helper is %q, want %q", thread, got, want)
		}
	}
}
