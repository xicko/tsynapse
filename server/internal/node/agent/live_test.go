package agent

import (
	"slices"
	"testing"
)

func wantLive(t *testing.T, report *notedReport, want ...string) {
	t.Helper()
	if !slices.Equal(report.live, want) {
		t.Fatalf("live %q, want %q", report.live, want)
	}
	report.live = nil
}

const (
	claudeBegin = `{"type":"stream_event","parent_tool_use_id":null,"event":{"type":"message_start","message":{"id":"m1"}}}`
	claudeText  = `{"type":"stream_event","event":{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}}`
	claudeHello = `{"type":"stream_event","event":{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"Hello"}}}`
)

func TestClaudePiecesBecomeLiveText(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	for _, line := range []string{
		claudeBegin,
		`{"type":"stream_event","event":{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"hm"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"abc"}}}`,
		`{"type":"assistant","message":{"id":"m1","content":[{"type":"thinking","thinking":"hm"}]}}`,
		`{"type":"stream_event","event":{"type":"content_block_stop","index":0}}`,
		claudeText,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"\n\n"}}}`,
		claudeHello,
		`{"type":"stream_event","parent_tool_use_id":"t1","event":{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"a helper"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":" there"}}}`,
		`{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"\n\nHello there"}]}}`,
		`{"type":"stream_event","event":{"type":"content_block_stop","index":1}}`,
		`{"type":"stream_event","event":{"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"t2","name":"Bash"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"{"}}}`,
		`{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"ls"}}]}}`,
		`{"type":"stream_event","event":{"type":"message_stop"}}`,
		`{"type":"stream_event","event":"something else"}`,
	} {
		talk.receive([]byte(line))
	}
	wantLive(t, report, "opens thinking0", "thinking0 += hm", "drops thinking0", "opens message3", "message3 += \n\nHello", "message3 +=  there", "lands message3 as message \n\nHello there")
	wantNoted(t, report, "message \n\nHello there", "tool Bash command: ls")
}

func TestAnAnswerThatClaudeStartsAgainIsThrownAway(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	for _, line := range []string{
		claudeBegin, claudeText, claudeHello,
		`{"type":"system","subtype":"api_retry","error":"overloaded"}`,
		`{"type":"stream_event","event":{"type":"message_start","message":{"id":"m2"}}}`,
		`{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"late"}]}}`,
		claudeText, claudeHello,
		`{"type":"assistant","message":{"id":"m2","content":[{"type":"text","text":"Hello"},{"type":"text","text":"never seen live"}]}}`,
	} {
		talk.receive([]byte(line))
	}
	wantLive(t, report, "opens message0", "message0 += Hello", "drops message0", "opens message3", "message3 += Hello", "lands message3 as message Hello")
	wantNoted(t, report, "message late", "message Hello", "message never seen live")
}

func TestAHalfWrittenAnswerIsKeptWhenTheTurnIsStopped(t *testing.T) {
	t.Parallel()
	for _, result := range []string{
		`{"type":"result","subtype":"success","is_error":false,"result":"","terminal_reason":"aborted_streaming"}`,
		`{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["interrupted"],"terminal_reason":"aborted_streaming"}`,
	} {
		report, talk, _ := converseWithClaude(t)
		if err := talk.send(prompt{text: "write"}); err != nil {
			t.Fatal(err)
		}
		for _, line := range []string{claudeBegin, claudeText, claudeHello, result} {
			talk.receive([]byte(line))
		}
		wantNoted(t, report, "working", "message Hello", "idle")
	}
	b := workingCodex(t)
	b.receive(
		`{"method":"item/agentMessage/delta","params":{"threadId":"thr","turnId":"t1","itemId":"i1","delta":"Half an"}}`,
		`{"method":"turn/completed","params":{"threadId":"thr","turn":{"id":"t1","status":"interrupted"}}}`,
	)
	wantNoted(t, b.report, "message Half an", "problem the turn was interrupted", "idle")
}

func workingCodex(t *testing.T) *codexBench {
	t.Helper()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	if err := b.talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	b.open()
	b.want(`"method":"turn/start"`)
	b.receive(`{"id":4,"result":{"turn":{"id":"t1","status":"inProgress"}}}`, `{"method":"turn/started","params":{"threadId":"thr","turn":{"id":"t1"}}}`)
	wantNoted(t, b.report, "working", "resume thr", "working", "working")
	return b
}

func TestAStepIsCheckedOnlyUntilSomethingElseIsKnown(t *testing.T) {
	t.Parallel()
	check := func(status, call string) string {
		return `{"type":"system","subtype":"permission_check_status","status":"` + status + `","tool_use_id":"` + call + `"}`
	}
	for name, test := range map[string]struct {
		lines []string
		want  []string
	}{
		"the check says that it is over": {[]string{check("checking", "a"), check("checking", "a"), check("done", "a"), check("done", "a")}, []string{"opens checking0", "drops checking0"}},
		"the step has its result": {
			[]string{check("checking", "a"), `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"a","content":"ok"}]}}`, check("done", "a")},
			[]string{"opens checking0", "drops checking0"},
		},
		"the turn is over":  {[]string{check("checking", "a"), `{"type":"result","subtype":"success","result":"ok"}`, check("done", "a")}, []string{"opens checking0", "drops checking0"}},
		"nothing was begun": {[]string{check("done", "a"), check("checking", ""), `{"type":"system","subtype":"permission_check_status","status":5}`}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			report, talk, _ := converseWithClaude(t)
			for _, line := range test.lines {
				talk.receive([]byte(line))
			}
			wantLive(t, report, test.want...)
		})
	}
}

func TestCodexPiecesBecomeLiveText(t *testing.T) {
	t.Parallel()
	b := workingCodex(t)
	b.receive(
		`{"method":"item/started","params":{"threadId":"thr","item":{"type":"reasoning","id":"r1"}}}`,
		`{"method":"item/reasoning/summaryPartAdded","params":{"threadId":"thr","itemId":"r1","summaryIndex":0}}`,
		`{"method":"item/reasoning/summaryTextDelta","params":{"threadId":"thr","itemId":"r1","delta":"first"}}`,
		`{"method":"item/reasoning/textDelta","params":{"threadId":"thr","itemId":"r1","delta":"the raw thought"}}`,
		`{"method":"item/reasoning/summaryPartAdded","params":{"threadId":"thr","itemId":"r1","summaryIndex":1}}`,
		`{"method":"item/reasoning/summaryTextDelta","params":{"threadId":"thr","itemId":"r1","delta":"second"}}`,
		`{"method":"item/completed","params":{"threadId":"thr","item":{"type":"reasoning","id":"r1","summary":["first","second"]}}}`,
	)
	wantLive(t, b.report, "opens thinking0", "thinking0 += first", "thinking0 += \n\n", "thinking0 += second", "lands thinking0 as ")
	b.receive(
		`{"method":"item/started","params":{"threadId":"other","item":{"type":"reasoning","id":"r2"}}}`,
		`{"method":"item/agentMessage/delta","params":{"threadId":"other","itemId":"x","delta":"a helper"}}`,
		`{"method":"item/agentMessage/delta","params":{"threadId":"thr","itemId":"i1","delta":" "}}`,
		`{"method":"item/started","params":{"threadId":"thr","item":{"type":"commandExecution","id":"c1","command":"make","cwd":"/work"}}}`,
		`{"method":"item/agentMessage/delta","params":{"threadId":"thr","itemId":"i1","delta":"Hello"}}`,
		`{"method":"item/commandExecution/outputDelta","params":{"threadId":"thr","itemId":"c1","delta":"building\n"}}`,
		`{"method":"item/commandExecution/outputDelta","params":{"threadId":"thr","itemId":"unknown","delta":"from an earlier turn\n"}}`,
		`{"method":"item/completed","params":{"threadId":"thr","item":{"type":"agentMessage","id":"i1","text":"Hello"}}}`,
		`{"method":"item/completed","params":{"threadId":"thr","item":{"type":"commandExecution","id":"c1","status":"completed","aggregatedOutput":"building\n"}}}`,
	)
	wantLive(t, b.report, "opens message0", "message0 +=  Hello", "opens output2 command", "output2 += building\n", "lands message0 as message Hello", "lands output2 as result command building\n")
	b.receive(
		`{"method":"item/agentMessage/delta","params":{"threadId":"thr","itemId":"i2","delta":"never finished"}}`,
		`{"method":"turn/completed","params":{"threadId":"thr","turn":{"id":"t1","status":"completed"}}}`,
		`{"method":"item/agentMessage/delta","params":{"threadId":"thr","itemId":"i3","delta":"after the turn"}}`,
	)
	wantLive(t, b.report, "opens message0", "message0 += never finished", "drops message0")
}

func TestStoppingATurnLeavesOutWhatWaits(t *testing.T) {
	t.Parallel()
	b := workingCodex(t)
	for _, text := range []string{"steered", "waits"} {
		if err := b.talk.send(prompt{text: text}); err != nil {
			t.Fatal(err)
		}
	}
	b.want(`"method":"turn/steer"`, `"text":"steered"`)
	if err := b.talk.interrupt(); err != nil {
		t.Fatal(err)
	}
	b.want(`"method":"turn/interrupt"`, `"threadId":"thr"`, `"turnId":"t1"`)
	b.receive(
		`{"id":6,"result":{}}`,
		`{"method":"turn/completed","params":{"threadId":"thr","turn":{"id":"t1","status":"interrupted"}}}`,
		`{"id":5,"error":{"code":-32600,"message":"no active turn"}}`,
	)
	b.wantSilence()
	wantNoted(t, b.report, "working", "working", "problem "+leftOut(1), "idle", "idle")
	if err := b.talk.send(prompt{text: "next"}); err != nil {
		t.Fatal(err)
	}
	b.want(`"method":"turn/start"`, `"text":"next"`)

	report, talk, sent := converseWithClaude(t)
	var second string
	for _, text := range []string{"one", "two"} {
		if err := talk.send(prompt{text: text}); err != nil {
			t.Fatal(err)
		}
		second = sent()
	}
	if err := talk.interrupt(); err != nil {
		t.Fatal(err)
	}
	report.noted = nil
	talk.receive([]byte(`{"type":"control_response","response":{"subtype":"success","request_id":"r","response":{"still_queued":[],"cancelled":["` + second + `","another"]}}}`))
	wantNoted(t, report, "problem "+leftOut(1))
}

func TestATurnThatHasNotStartedIsStoppedAsSoonAsItDoes(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	if err := b.talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	b.open()
	b.want(`"method":"turn/start"`)
	if err := b.talk.interrupt(); err != nil {
		t.Fatal(err)
	}
	b.receive(`{"id":4,"result":{"turn":{"id":"t1","status":"inProgress"}}}`)
	b.wantSilence()
	b.receive(`{"method":"turn/started","params":{"threadId":"thr","turn":{"id":"t1"}}}`)
	b.want(`"method":"turn/interrupt"`, `"turnId":"t1"`)

	early := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	if err := early.talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	if err := early.talk.interrupt(); err != nil {
		t.Fatal(err)
	}
	early.open()
	early.wantSilence()
	wantNoted(t, early.report, "working", "idle", "resume thr")
}
