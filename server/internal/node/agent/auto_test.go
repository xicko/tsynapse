//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	harmless  = "use Bash {\"command\":\"make test\"}"
	risky     = "use Deploy {\"command\":\"risky push\"}"
	anEdit    = "use Edit {\"file_path\":\"a.txt\",\"diff\":\"x\"}"
	fromSlow  = "use Bash {\"command\":\"slow check\"}"
	stoppedIt = ": " + agenttest.BlockedBecause
)

func (b *bench) requestAuto(provider, folder, prompt string) nodelink.AgentStart {
	request := b.requestThatAsks(provider, folder, prompt)
	request.ApprovalPolicy = policyAuto
	return request
}

func (b *bench) acted(id string) []nodelink.AgentActing {
	var told []nodelink.AgentActing
	for _, event := range b.hub.received(id) {
		if event.Acting != nil {
			told = append(told, *event.Acting)
		}
	}
	return told
}

func (b *bench) wantActing(id string, want ...nodelink.AgentActing) {
	b.t.Helper()
	until.True(b.t, "the agent tells how it acts", func() bool { return len(b.acted(id)) >= len(want) })
	if told := b.acted(id); !slices.Equal(told, want) {
		b.t.Fatalf("the agent told %+v instead of %+v", told, want)
	}
}

func (b *bench) stops(id string) []string {
	var lines []string
	for _, event := range b.hub.received(id) {
		if strings.HasPrefix(event.Detail, "stopped by ") && event.Kind == "state" && event.State == "" && event.Tool == "" {
			lines = append(lines, event.Detail)
		}
	}
	return lines
}

func TestAutoWorksWithoutAQuestion(t *testing.T) {
	t.Parallel()
	for provider, settled := range map[string]string{claudeName: "  auto", codexName: "  on-request workspace-write auto_review"} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.requestAuto(provider, folder, "settings\n"+harmless+"\n"+anEdit+"\nsay done"))
			b.waitForMessage(id, settled)
			b.waitForMessage(id, "done")
			b.waitForRests(id, 1)
			if asked := b.hub.requests(); len(asked) > 0 {
				t.Fatalf("the hub was asked %+v", asked)
			}
			if !agenttest.Used(t, folder, "Bash") || !agenttest.Used(t, folder, "Edit") || len(b.stops(id)) > 0 {
				t.Fatalf("the agent was held up: %q", b.stops(id))
			}
			b.wantActing(id, nodelink.AgentActing{Policy: policyAuto})
		})
	}
}

func TestAStartWaitsLongerForAutoThanAListOfAgents(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		each time.Duration
		want string
	}{
		"a busy computer":             {4 * time.Second, ""},
		"a program without an answer": {time.Hour, nodelink.AgentRefusesAuto},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				defer until.StillAfter(2 * test.each)
				executor := New(config.Node{}, slog.New(slog.DiscardHandler))
				executor.versions.check(t.Context(), claudeName, func(context.Context) (string, error) {
					<-time.After(test.each)
					return agenttest.ClaudeVersion, nil
				})
				executor.models.check(t.Context(), claudeName+" "+agenttest.ClaudeVersion+" "+claudeName, func(context.Context) (offered, error) {
					<-time.After(2 * test.each)
					return offered{auto: true}, nil
				})
				if because := executor.withoutAuto(t.Context(), claude{}, claudeName, policyAuto); because != test.want {
					t.Fatalf("no Auto because %q, want %q", because, test.want)
				}
			})
		})
	}
}

func TestWhatAutoStopsIsALineAndThenOneQuestion(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
	id := b.start(b.requestAuto(claudeName, folder, strings.Repeat(risky+"\n", 3)+"say stopped three times\nawait\n"+risky))
	b.waitForMessage(id, "stopped three times")
	if want := slices.Repeat([]string{"stopped by Claude Code" + stoppedIt}, 3); !slices.Equal(b.stops(id), want) {
		t.Fatalf("the hub was told %q", b.stops(id))
	}
	if len(b.hub.requests()) > 0 || agenttest.Used(t, folder, "Deploy") {
		t.Fatal("a stopped action was asked about or ran")
	}
	b.say(id, "say go on")
	b.waitForRests(id, 1)
	asked := b.hub.requests()
	if len(asked) != 1 || asked[0].Tool != "Deploy" || !strings.Contains(asked[0].Summary, "risky push") || !agenttest.Used(t, folder, "Deploy") {
		t.Fatalf("the hub was asked %+v", asked)
	}
}

func TestWhatTheReviewOfCodexStopsIsALine(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.requestAuto(codexName, folder, risky+"\n"+fromSlow+"\nsay done"))
	b.waitForMessage(id, "done")
	want := []string{"stopped by Codex" + stoppedIt, "stopped by Codex: " + reviewTookTooLong}
	if !slices.Equal(b.stops(id), want) || len(b.hub.requests()) > 0 {
		t.Fatalf("the hub was told %q and asked %+v", b.stops(id), b.hub.requests())
	}
	if agenttest.Used(t, folder, "Deploy") || agenttest.Used(t, folder, "Bash") {
		t.Fatal("a stopped action ran")
	}
}

func TestAnAgentWithoutAutoAsksAndSaysWhy(t *testing.T) {
	t.Parallel()
	outdate := func(b *bench, provider string) { b.computer.Outdate(provider) }
	manage := func(b *bench, provider string) { b.computer.Manage(provider) }
	for name, test := range map[string]struct {
		provider string
		model    string
		change   func(b *bench, provider string)
		settled  string
		want     nodelink.AgentActing
	}{
		"a model without it":             {claudeName, agenttest.ModelWithoutAuto, nil, "old-model  default", nodelink.AgentActing{Policy: policyAsk, Because: nodelink.AgentModelHasNoAuto}},
		"an account without it":          {claudeName, "opus", manage, "opus  default", nodelink.AgentActing{Policy: policyAsk, Because: nodelink.AgentRefusesAuto}},
		"an old Claude Code":             {claudeName, "opus", outdate, "opus  default", nodelink.AgentActing{Policy: policyAsk, Because: nodelink.AgentProgramHasNoAuto}},
		"an old Codex":                   {codexName, "", outdate, "  on-request workspace-write", nodelink.AgentActing{Policy: policyEdit, Because: nodelink.AgentProgramHasNoAuto}},
		"a Codex that has to ask always": {codexName, "", manage, "  on-request workspace-write", nodelink.AgentActing{Policy: policyEdit, Because: nodelink.AgentRefusesAuto}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			if test.change != nil {
				test.change(b, test.provider)
			}
			folder := b.computer.Folder("app")
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
			request := b.requestAuto(test.provider, folder, "settings\n"+harmless+"\nsay done")
			request.Model = test.model
			id := b.start(request)
			b.waitForMessage(id, test.settled)
			b.waitForMessage(id, "done")
			b.waitForRests(id, 1)
			if asked := b.hub.requests(); len(asked) != 1 || !agenttest.Used(t, folder, "Bash") {
				t.Fatalf("the hub was asked %+v", asked)
			}
			b.say(id, "say again")
			b.waitForRests(id, 2)
			b.wantActing(id, test.want)
		})
	}
}

func TestAutoFollowsTheModel(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.requestAuto(claudeName, b.computer.Folder("app"), "say hi")
	request.Model = "opus"
	id := b.start(request)
	b.waitForRests(id, 1)
	for index, model := range []string{agenttest.ModelWithoutAuto, "sonnet"} {
		if err := b.adjust(id, choices{model: model, policy: policyAuto}); err != nil {
			t.Fatal(err)
		}
		b.say(id, "settings")
		b.waitForRests(id, index+2)
	}
	b.waitForMessage(id, agenttest.ModelWithoutAuto+"  default")
	b.waitForMessage(id, "sonnet  auto")
	b.wantActing(id,
		nodelink.AgentActing{Policy: policyAuto},
		nodelink.AgentActing{Policy: policyAsk, Because: nodelink.AgentModelHasNoAuto},
		nodelink.AgentActing{Policy: policyAuto},
	)
}

func TestAnAgentEntersAutoWithANewProcessAndLeavesItAtOnce(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
	request := b.requestThatAsks(claudeName, folder, "say ready\nawait")
	id := b.start(request)
	b.waitForMessage(id, "ready")
	if err := b.adjust(id, choices{policy: policyAuto}); !errors.Is(err, errOnlyAtRest) {
		t.Fatalf("a working agent became automatic: %v", err)
	}
	b.say(id, "say the end")
	b.waitForRests(id, 1)
	if err := b.adjust(id, choices{policy: policyAuto}); err != nil {
		t.Fatal(err)
	}
	next := b.requestAuto(claudeName, folder, "say second\nawait\nsettings\n"+harmless)
	next.SessionID, next.Run, next.ResumeToken, next.LastEvent = id, 2, id, int64(len(b.hub.received(id)))
	b.start(next)
	b.waitForMessage(id, "second")
	adjusted := nodelink.AgentAdjust{SessionID: id, Run: 2, ApprovalPolicy: policyAsk}
	if err := b.call(nodelink.MethodAgentAdjust, adjusted, nil); err != nil {
		t.Fatal(err)
	}
	if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 2, Text: "say go on"}, nil); err != nil {
		t.Fatal(err)
	}
	b.waitForMessage(id, "  default")
	b.waitForRequests(1)
	adjusted.ApprovalPolicy = policyAuto
	b.waitForRests(id, 2)
	if err := b.call(nodelink.MethodAgentAdjust, adjusted, nil); err != nil {
		t.Fatalf("an agent that began in Auto did not go back: %v", err)
	}
	b.wantActing(id, nodelink.AgentActing{Policy: policyAuto})
}

func TestCodexTakesAutoWithItsNextTurn(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		change  func(b *bench)
		settled string
		want    nodelink.AgentActing
	}{
		"now":        {func(*bench) {}, "  on-request workspace-write auto_review", nodelink.AgentActing{Policy: policyAuto}},
		"an old one": {func(b *bench) { b.computer.Outdate(codexName) }, "  on-request workspace-write", nodelink.AgentActing{Policy: policyEdit, Because: nodelink.AgentProgramHasNoAuto}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			test.change(b)
			id := b.start(b.requestThatAsks(codexName, b.computer.Folder("app"), "say hi"))
			b.waitForRests(id, 1)
			if err := b.adjust(id, choices{policy: policyAuto}); err != nil {
				t.Fatal(err)
			}
			b.say(id, "settings")
			b.waitForMessage(id, test.settled)
			b.waitForRests(id, 2)
			b.wantActing(id, test.want)
		})
	}
}

func TestAutoWaitsForThePlan(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			answers := b.answersLater()
			request := b.requestAuto(name, folder, harmless+"\nplan the draft\nuse Write {\"file_path\":\"a.txt\",\"diff\":\"x\"}\n"+harmless+"\nsay done")
			request.Plans = true
			id := b.start(request)
			if asked := b.waitForRequests(1)[0]; asked.Kind != nodelink.AgentAsksPlan {
				t.Fatalf("the hub was asked %+v", asked)
			}
			if agenttest.Used(t, folder, "Bash") || len(b.acted(id)) > 0 {
				t.Fatal("the agent was automatic before its plan was approved")
			}
			answers <- nodelink.AgentDecision{Allowed: true}
			b.waitForMessage(id, "done")
			b.wantActing(id, nodelink.AgentActing{Policy: policyAuto})
			if asked := b.hub.requests(); len(asked) != 1 || !agenttest.Used(t, folder, "Bash") || !agenttest.Used(t, folder, "Write") {
				t.Fatalf("after the plan the hub was asked %+v", asked)
			}
		})
	}
}

func TestAutoNeverAnswersAQuestion(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.requestAuto(name, b.computer.Folder("app"), `ask [{"question":"Which?","header":"Pick","id":"q","options":[{"label":"One","description":"1"},{"label":"Two","description":"2"}],"multiSelect":false}]`))
			if asked := b.waitForRequests(1)[0]; asked.Kind != nodelink.AgentAsksQuestion {
				t.Fatalf("the hub was asked %+v", asked)
			}
			if got := latest(b.hub.received(id)); got.State == stateIdle {
				t.Fatal("the agent went on without an answer")
			}
		})
	}
}

func TestAutoAloneLeavesTheAutomaticModeOn(t *testing.T) {
	t.Parallel()
	for policy, isOff := range map[string]bool{policyAsk: true, policyEdit: true, policyReadOnly: true, policyAuto: false} {
		launched, err := claude{}.launch(run{sessionID: "id", program: "/bin/claude", policy: policy, requests: newClaudeRequests(0, nil)})
		if err != nil {
			t.Fatal(err)
		}
		launched.close()
		var settings map[string]any
		if err := json.Unmarshal([]byte(launched.arguments[slices.Index(launched.arguments, "--settings")+1]), &settings); err != nil {
			t.Fatal(err)
		}
		if (settings["disableAutoMode"] == "disable") != isOff || settings["useAutoModeDuringPlan"] != false {
			t.Errorf("%s runs with %+v", policy, settings)
		}
	}
}

func TestAProgramSaysWhetherItHasAuto(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Outdate(claudeName)
	var answer nodelink.AgentProviders
	if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
		t.Fatal(err)
	}
	for _, provider := range answer.Providers {
		if has := slices.Contains(provider.Offers, nodelink.AgentOffersAuto); has != (provider.Name == codexName) {
			t.Errorf("%s offers %q", provider.Name, provider.Offers)
		}
	}
	for help, want := range map[string]bool{
		"--permission-mode <mode>  (choices: \"plan\",\n    \"auto\")\n  --print": true,
		"--permission-mode <mode>  (choices: \"plan\")\n  --auto \"auto\"":        false,
		"--print \"auto\"": false,
	} {
		if hasClaudeAuto(help) != want {
			t.Errorf("%q has Auto = %v", help, !want)
		}
	}
}

func TestOnlyWhatTheProgramStoppedByItselfIsTold(t *testing.T) {
	t.Parallel()
	noted := &notedReport{}
	talk := claude{}.converse(run{policy: policyAuto, report: noted, requests: newClaudeRequests(0, func(context.Context, asking) nodelink.AgentDecision { return nodelink.AgentDecision{} })}, func(any) error { return nil })
	for _, kind := range []string{"classifier", "hook", "permissionPromptTool", "rule"} {
		line, err := json.Marshal(map[string]any{"type": "system", "subtype": "permission_denied", "decision_reason_type": kind, "decision_reason": kind})
		if err != nil {
			t.Fatal(err)
		}
		talk.receive(line)
	}
	if want := []string{"Claude Code classifier", "Claude Code rule"}; !slices.Equal(noted.stops, want) {
		t.Fatalf("told %q", noted.stops)
	}
}

func TestEveryOtherPolicyIsStricterThanAuto(t *testing.T) {
	t.Parallel()
	for _, policy := range []string{policyReadOnly, policyAsk, policyEdit} {
		if !isStricter(policy, policyAuto) || isStricter(policyAuto, policy) {
			t.Errorf("%s keeps what was allowed in Auto", policy)
		}
	}
}

func TestAYesForTheSessionInAutoEndsWithAStricterPolicy(t *testing.T) {
	t.Parallel()
	const push = "use Bash {\"command\":\"risky push\"}"
	b := startBench(t, nil)
	b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision {
		return nodelink.AgentDecision{Allowed: true, ForSession: true}
	})
	untilItAsks := strings.Repeat(push+"\n", 4)
	id := b.start(b.requestAuto(claudeName, b.computer.Folder("app"), untilItAsks))
	b.waitForRests(id, 1)
	b.say(id, untilItAsks)
	b.waitForRests(id, 2)
	if asked := len(b.hub.requests()); asked != 1 || len(b.stops(id)) != 6 {
		t.Fatalf("the hub was asked %d times about the same command, after %q", asked, b.stops(id))
	}
	if err := b.adjust(id, choices{policy: policyEdit}); err != nil {
		t.Fatal(err)
	}
	b.say(id, push)
	b.waitForRests(id, 3)
	if asked := len(b.hub.requests()); asked != 2 {
		t.Fatalf("after the stricter policy the hub was asked %d times", asked)
	}
}

func TestAutoOutlivesAUsageLimit(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	request := b.patient(claudeName, folder, inHours(3)+"\nsettings\n"+harmless+"\nsay done")
	request.ApprovalPolicy = policyAuto
	id := b.start(request)
	b.waitsUntil(id, stateWorking, 3*time.Hour)
	agenttest.Lift(t, folder)
	b.waitForMessage(id, "done")
	if !slices.Contains(messagesOf(b.hub.received(id)), "  auto") || !agenttest.Used(t, folder, "Bash") || len(b.hub.requests()) > 0 {
		t.Fatalf("after the limit the agent said %q", messagesOf(b.hub.received(id)))
	}
}
