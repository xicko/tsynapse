//go:build darwin || linux

package agent

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/ownerkey/ownerkeytest"
	"github.com/xicko/tsynapse/server/internal/until"
)

const readyThenWait = "say ready\nawait\n"

func consentIn(t *testing.T, phones ...ownerkeytest.Phone) func(*Executor) {
	t.Helper()
	folder := ownerkeytest.Folder(t)
	for _, phone := range phones {
		if err := ownerkeytest.Place(folder, ownerkeytest.Administrator).Allow(phone.Key, ownerkey.WithoutChecks); err != nil {
			t.Fatal(err)
		}
	}
	return func(executor *Executor) {
		executor.consent = &ownerConsent{
			place: func() (ownerkey.Place, error) { return ownerkeytest.Place(folder, ownerkeytest.SomeUser), nil },
			self:  func(context.Context) (string, string, error) { return "nDESK1CNTRL", "desk", nil },
		}
	}
}

func benchWithOwner(t *testing.T) (*bench, ownerkeytest.Phone) {
	t.Helper()
	phone := ownerkeytest.NewPhone(t)
	return startBench(t, consentIn(t, phone)), phone
}

func (b *bench) askOwner(id string, phone ownerkeytest.Phone) (asked nodelink.AgentOwnerAsked, err error) {
	b.t.Helper()
	err = b.call(nodelink.MethodAgentAskOwner, nodelink.AgentOwnerAsk{SessionID: id, Run: 1, PublicKey: phone.Key.Encoded()}, &asked)
	return asked, err
}

func (b *bench) skipChecks(id string, signature []byte) error {
	b.t.Helper()
	return b.call(nodelink.MethodAgentSkipChecks, nodelink.AgentSkipChecks{SessionID: id, Run: 1, Signature: signature}, nil)
}

func (b *bench) letSkip(id string, phone ownerkeytest.Phone) {
	b.t.Helper()
	asked, err := b.askOwner(id, phone)
	if err != nil || asked.Statement == nil {
		b.t.Fatalf("the owner was asked %+v: %v", asked, err)
	}
	if err := b.skipChecks(id, phone.Sign(b.t, *asked.Statement)); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) checkAgain(id string) {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentCheckAgain, nodelink.AgentCheckAgain{SessionID: id, Run: 1}, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) skipped(id string) []string {
	var tools []string
	for _, event := range b.hub.received(id) {
		if event.Detail == skippedDetail {
			tools = append(tools, event.Tool)
		}
	}
	return tools
}

func (b *bench) waitForChecks(id, detail string) {
	b.t.Helper()
	b.waitFor(id, "the checks are on again", func(event nodelink.AgentEvent) bool { return event.ChecksAgain && event.Detail == detail })
}

func TestWithoutChecksTheComputerSaysYesByItself(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for _, policy := range []string{policyAsk, policyEdit, policyAuto} {
			t.Run(name+" "+policy, func(t *testing.T) {
				t.Parallel()
				b, phone := benchWithOwner(t)
				folder := b.computer.Folder("app")
				isReviewedForTheTurn := name == codexName && policy == policyAuto
				request := b.requestThatAsks(name, folder, readyThenWait+"say first")
				request.ApprovalPolicy = policy
				id := b.start(request)
				b.waitForMessage(id, "ready")
				b.letSkip(id, phone)
				if isReviewedForTheTurn {
					b.say(id, "say the end of the turn")
					b.waitForRests(id, 1)
				}
				b.say(id, harmless+"\n"+risky+"\n"+anEdit+"\nsay done")
				b.waitForMessage(id, "done")
				if asked := b.hub.requests(); len(asked) > 0 || len(b.stops(id)) > 0 {
					t.Fatalf("the hub was asked %+v and told %q", asked, b.stops(id))
				}
				for _, tool := range []string{"Bash", "Deploy", "Edit"} {
					if !agenttest.Used(t, folder, tool) {
						t.Errorf("%s did not run", tool)
					}
				}
				if told := b.skipped(id); len(told) < 2 {
					t.Fatalf("the session shows only %q", told)
				}
			})
		}
	}
}

func TestOnlyAnAllowedKeyIsAskedToSign(t *testing.T) {
	t.Parallel()
	allowed, other := ownerkeytest.NewPhone(t), ownerkeytest.NewPhone(t)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for name, phones := range map[string][]ownerkeytest.Phone{"no key": nil, "another key": {allowed}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, consentIn(t, phones...))
			id := b.start(b.request(claudeName, b.computer.Folder("app"), "say hi"))
			b.waitForRests(id, 1)
			asked, err := b.askOwner(id, other)
			if err != nil || asked.Statement != nil || asked.Program != program {
				t.Fatalf("the owner was asked %+v: %v", asked, err)
			}
		})
	}
}

func TestTheStatementSaysWhatItMeans(t *testing.T) {
	t.Parallel()
	b, phone := benchWithOwner(t)
	id := b.start(b.request(codexName, b.computer.Folder("app"), "say hi"))
	b.waitForRests(id, 1)
	asked, err := b.askOwner(id, phone)
	if err != nil || asked.Statement == nil {
		t.Fatalf("the owner was asked %+v: %v", asked, err)
	}
	told := *asked.Statement
	if told.Action != ownerkey.WithoutChecks || told.Subject != id || told.Computer != "nDESK1CNTRL" || told.ComputerName != "desk" {
		t.Fatalf("the statement is %+v", told)
	}
	if told.About != "Every command and every change to a file without asking you: Codex in the folder “app”, until its program ends." {
		t.Fatalf("the statement says %q", told.About)
	}
	long := b.start(b.request(codexName, b.computer.Folder("app will only read, and asks before each command\n\n\u202eold"), "say hi"))
	b.waitForRests(long, 1)
	asked, err = b.askOwner(long, phone)
	if err != nil || asked.Statement == nil || asked.Statement.About != "Every command and every change to a file without asking you: Codex in the folder “app will only read, and asks before eac…”, until its program ends." {
		t.Fatalf("the owner was asked %+v: %v", asked, err)
	}
}

func TestASignatureCountsOnlyForTheProgramThatAsked(t *testing.T) {
	t.Parallel()
	b, phone := benchWithOwner(t)
	request := b.request(claudeName, b.computer.Folder("app"), "say hi")
	id := b.start(request)
	b.waitForRests(id, 1)
	asked, err := b.askOwner(id, phone)
	if err != nil || asked.Statement == nil {
		t.Fatalf("the owner was asked %+v: %v", asked, err)
	}
	b.end(id)
	request.Run, request.ResumeToken, request.Prompt, request.Directory = 2, id, "say again", b.computer.Folder("other")
	request.LastEvent = int64(len(b.hub.received(id)))
	b.start(request)
	b.waitForMessage(id, "again")
	later := nodelink.AgentSkipChecks{SessionID: id, Run: 2, Signature: phone.Sign(t, *asked.Statement)}
	if err := b.call(nodelink.MethodAgentSkipChecks, later, nil); !errors.Is(err, errAskedTooLate) {
		t.Fatalf("the next program took the signature: %v", err)
	}
}

func TestASignatureCountsOnceAndOnlyForWhatItSays(t *testing.T) {
	t.Parallel()
	b, phone := benchWithOwner(t)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say hi"))
	other := b.start(b.request(claudeName, b.computer.Folder("other"), "say hi"))
	b.waitForRests(id, 1)
	b.waitForRests(other, 1)
	if err := b.skipChecks(id, phone.Sign(t, ownerkey.Statement{})); !errors.Is(err, errAskedTooLate) {
		t.Fatalf("without a question the answer was %v", err)
	}
	ask := func() ownerkey.Statement {
		asked, err := b.askOwner(id, phone)
		if err != nil || asked.Statement == nil {
			t.Fatalf("the owner was asked %+v: %v", asked, err)
		}
		return *asked.Statement
	}
	changed := ask()
	changed.About = "Read one file."
	if err := b.skipChecks(id, phone.Sign(t, changed)); !errors.Is(err, errBadSignature) {
		t.Fatalf("other words were accepted: %v", err)
	}
	if err := b.skipChecks(id, ownerkeytest.NewPhone(t).Sign(t, ask())); !errors.Is(err, errBadSignature) {
		t.Fatalf("another key was accepted: %v", err)
	}
	signature := phone.Sign(t, ask())
	if err := b.skipChecks(other, signature); err == nil {
		t.Fatal("the signature counted for another session")
	}
	if err := b.skipChecks(id, signature); err != nil {
		t.Fatal(err)
	}
	b.checkAgain(id)
	if err := b.skipChecks(id, signature); !errors.Is(err, errAskedTooLate) {
		t.Fatalf("the signature counted twice: %v", err)
	}
}

func TestReadingOnlyAndAnOpenPlanKeepTheChecks(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, phone := benchWithOwner(t)
			reads := b.request(name, b.computer.Folder("reads"), "say hi")
			reads.ApprovalPolicy = policyReadOnly
			id := b.start(reads)
			b.waitForRests(id, 1)
			if _, err := b.askOwner(id, phone); !errors.Is(err, errOnlyReads) {
				t.Fatalf("an agent that only reads: %v", err)
			}
			answers := b.answersLater()
			planning := b.start(b.requestToPlan(name, b.computer.Folder("plans"), policyEdit))
			b.waitForRequests(1)
			if _, err := b.askOwner(planning, phone); !errors.Is(err, errPlanFirst) {
				t.Fatalf("an agent that plans: %v", err)
			}
			answers <- nodelink.AgentDecision{Allowed: true}
			b.waitForMessage(planning, "done")
			if _, err := b.askOwner(planning, phone); err != nil {
				t.Fatalf("after the yes to the plan: %v", err)
			}
		})
	}
}

func TestAQuestionStillReachesTheOwner(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, phone := benchWithOwner(t)
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision {
				return nodelink.AgentDecision{Allowed: true, Answers: []nodelink.AgentAnswer{{Choices: []int64{1}}}}
			})
			id := b.start(b.requestThatAsks(name, b.computer.Folder("app"), "say hi"))
			b.waitForRests(id, 1)
			b.letSkip(id, phone)
			b.say(id, "ask ["+storeQuestion+"]\n"+harmless)
			b.waitForRests(id, 2)
			if asked := b.hub.requests(); len(asked) != 1 || asked[0].Kind != nodelink.AgentAsksQuestion {
				t.Fatalf("the hub was asked %+v", asked)
			}
		})
	}
}

func TestTheChecksComeBackInTheMiddleOfATurn(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for _, policy := range []string{policyAsk, policyAuto} {
			t.Run(name+" "+policy, func(t *testing.T) {
				t.Parallel()
				b, phone := benchWithOwner(t)
				folder := b.computer.Folder("app")
				request := b.requestThatAsks(name, folder, "say hi")
				request.ApprovalPolicy = policy
				id := b.start(request)
				b.waitForRests(id, 1)
				b.letSkip(id, phone)
				b.say(id, harmless+"\n"+readyThenWait+risky)
				b.waitForMessage(id, "ready")
				b.checkAgain(id)
				b.checkAgain(id)
				b.waitForChecks(id, checksAgainDetail)
				b.say(id, "say go on")
				before := len(b.skipped(id))
				isStoppedByTheVendor := name == claudeName && policy == policyAuto
				if isStoppedByTheVendor {
					until.True(t, "the vendor stops it again", func() bool { return len(b.stops(id)) == 1 })
				} else if asked := b.waitForRequests(1); !strings.Contains(asked[0].Summary, "risky push") {
					t.Fatalf("the hub was asked %+v", asked)
				}
				if agenttest.Used(t, folder, "Deploy") || len(b.skipped(id)) != before || !agenttest.Used(t, folder, "Bash") {
					t.Fatal("the computer still said yes by itself")
				}
			})
		}
	}
}

func TestAutoIsBackAfterTheChecks(t *testing.T) {
	t.Parallel()
	for provider, want := range map[string]struct{ without, again string }{
		claudeName: {"  default", "  auto"},
		codexName:  {"  on-request workspace-write", "  on-request workspace-write auto_review"},
	} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b, phone := benchWithOwner(t)
			id := b.start(b.requestAuto(provider, b.computer.Folder("app"), "say hi"))
			b.waitForRests(id, 1)
			b.letSkip(id, phone)
			b.say(id, "settings")
			b.waitForRests(id, 2)
			b.waitForMessage(id, want.without)
			b.checkAgain(id)
			b.say(id, "settings")
			b.waitForRests(id, 3)
			b.waitForMessage(id, want.again)
		})
	}
}

func TestTheChecksComeBackByThemselves(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		detail string
		change func(b *bench, id string)
	}{
		"another policy": {checksAgainDetail, func(b *bench, id string) {
			if err := b.adjust(id, choices{policy: policyEdit}); err != nil {
				b.t.Fatal(err)
			}
		}},
		"the end of the program":  {endOfSkipping, func(b *bench, id string) { b.end(id) }},
		"a crash of the program":  {endOfSkipping, func(b *bench, id string) { b.say(id, "crash") }},
		"a usage limit that ends": {limitEndsSkipping, func(b *bench, id string) { b.say(id, inHours(3)) }},
		"a long usage limit":      {limitEndsSkipping, func(b *bench, id string) { b.say(id, inHours(30)) }},
	} {
		for _, provider := range names {
			t.Run(provider+" "+name, func(t *testing.T) {
				t.Parallel()
				b, phone := benchWithOwner(t)
				id := b.start(b.patient(provider, b.computer.Folder("app"), "say hi"))
				b.waitForRests(id, 1)
				b.letSkip(id, phone)
				test.change(b, id)
				b.waitForChecks(id, test.detail)
			})
		}
	}
}

func TestANewProgramOfTheSessionAsksAgain(t *testing.T) {
	t.Parallel()
	b, phone := benchWithOwner(t)
	folder := b.computer.Folder("app")
	request := b.request(claudeName, folder, "say hi")
	id := b.start(request)
	b.waitForRests(id, 1)
	b.letSkip(id, phone)
	b.end(id)
	request.Run, request.ResumeToken, request.Prompt = 2, id, harmless
	request.LastEvent = int64(len(b.hub.received(id)))
	b.start(request)
	if asked := b.waitForRequests(1); asked[0].Tool != "Bash" || agenttest.Used(t, folder, "Bash") {
		t.Fatalf("the hub was asked %+v", asked)
	}
	if err := b.skipChecks(id, nil); !errors.Is(err, errNotRunning) {
		t.Fatalf("an answer for the program before counted: %v", err)
	}
	if slices.Contains(b.skipped(id), "Bash") {
		t.Fatal("the computer said yes by itself")
	}
}
