//go:build darwin || linux

package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const phoneToolNames = "answer_permission give_back_phone install_app list_phones look_at_phone open_app pick_file press_key read_app_log swipe take_phone tap type_text"

func TestAnAgentGetsTheToolsForAPhone(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, b.computer.Folder("app"), "crew")
		request.Crew, request.Phones = nodelink.CrewNone, true
		b.waitForText(b.start(request), "You can use "+phoneToolNames)
		request = b.request(provider, b.computer.Folder("app"), "crew")
		request.Crew, request.Phones = nodelink.CrewWorker, true
		b.waitForText(b.start(request), "You are a answer_permission give_back_phone install_app list_phones look_at_phone message_manager name_work open_app pick_file press_key read_app_log swipe take_phone tap type_text")
		request = b.request(provider, b.computer.Folder("app"), "crew")
		request.Crew, request.Phones, request.ApprovalPolicy = nodelink.CrewNone, true, policyReadOnly
		b.waitForText(b.start(request), "no tools")
	}
}

func TestThePhonesComeAndGoWhileTheAgentRuns(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request("claude", b.computer.Folder("app"), "say ready")
	request.Crew = nodelink.CrewWorker
	sessionID := b.start(request)
	b.waitForState(sessionID, stateIdle)
	for _, step := range []struct {
		phones bool
		text   string
	}{
		{true, "You are a answer_permission give_back_phone install_app list_phones look_at_phone message_manager name_work open_app pick_file press_key read_app_log swipe take_phone tap type_text"},
		{false, "You are a message_manager name_work"},
	} {
		if err := b.call(nodelink.MethodAgentCrewRole, nodelink.AgentCrewRole{SessionID: sessionID, Run: 1, Role: nodelink.CrewWorker, Phones: step.phones}, nil); err != nil {
			t.Fatal(err)
		}
		if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: sessionID, Run: 1, Text: "crew"}, nil); err != nil {
			t.Fatal(err)
		}
		b.waitForText(sessionID, step.text)
	}
}

func TestTheAgentSeesThePictureOfThePhone(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		if ask.Tool != nodelink.PhoneTap || string(ask.Arguments) != `{"element":"e7"}` {
			return nodelink.AgentCrewAnswer{Text: "asked for " + ask.Tool + string(ask.Arguments), Failed: true}, nil
		}
		return nodelink.AgentCrewAnswer{Text: "This is the screen.", Shown: "> e1 [button]", Picture: []byte("a picture")}, nil
	}
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, b.computer.Folder("app"), `crew tap {"element":"e7"}`)
		request.Crew, request.Phones = nodelink.CrewNone, true
		b.waitForText(b.start(request), "answered: This is the screen.\n> e1 [button]\n[image/jpeg of 9 bytes]")
	}
}

func TestWhatThePhoneShowsStaysOutOfTheSession(t *testing.T) {
	t.Parallel()
	blocks := `[{"type":"text","text":"This is the screen."},{"type":"text","text":"> private message"},{"type":"image","source":{"type":"base64","data":"cHJpdmF0ZQ=="}}]`
	for _, test := range []struct {
		tool, want string
	}{
		{"mcp__tsynapse__tap", "This is the screen."},
		{"mcp__tsynapse__read_notifications", "This is the screen."},
		{"mcp__other__tap", "This is the screen.\n> private message\n[image]"},
		{"mcp__tsynapse__read_worker", "This is the screen.\n> private message\n[image]"},
	} {
		report, talk, _ := converseWithClaude(t)
		talk.receive([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"` + test.tool + `","input":{"element":"e7"}}]}}`))
		talk.receive([]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":` + blocks + `}]}}`))
		wantNoted(t, report, "tool "+test.tool+" element: e7", "result "+test.tool+" "+test.want)
	}
	codex := codexCrewOutput([]byte(`{"content":` + blocks + `,"structuredContent":null}`))
	if codex != "This is the screen." || strings.Contains(codex, "private") {
		t.Errorf("Codex: the session shows %q", codex)
	}
}

func TestALostAnswerAboutAPhoneSaysWhatToDo(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.crew = func(context.Context, nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		return nodelink.AgentCrewAnswer{}, nodelink.ErrDisconnected
	}
	request := b.request("claude", b.computer.Folder("app"), `crew install_app {"file":"app.apk"}`)
	request.Crew, request.Phones = nodelink.CrewNone, true
	b.waitForText(b.start(request), "failed: "+errPhoneUnclear.Error())
}
