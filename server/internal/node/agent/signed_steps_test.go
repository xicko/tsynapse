//go:build darwin || linux

package agent

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/ownerkey/ownerkeytest"
)

const (
	asRoot      = "use Bash {\"command\":\"sudo make install\"}"
	notReadable = "use Bash {\"command\":\"$tool all\"}"
)

type guarded struct {
	*bench
	phone  ownerkeytest.Phone
	folder string
}

func guardedBench(t *testing.T, actions ...string) guarded {
	t.Helper()
	made := guarded{phone: ownerkeytest.NewPhone(t), folder: t.TempDir()}
	made.allow(t, actions...)
	made.bench = startBench(t, func(executor *Executor) {
		executor.consent = &ownerConsent{
			place: func() (ownerkey.Place, error) { return ownerkeytest.Place(made.folder, ownerkeytest.SomeUser), nil },
			self:  func(context.Context) (string, string, error) { return "nDESK1CNTRL", "desk", nil },
		}
	})
	return made
}

func (g guarded) allow(t *testing.T, actions ...string) {
	t.Helper()
	for _, action := range actions {
		if err := ownerkeytest.Place(g.folder, ownerkeytest.Administrator).Allow(g.phone.Key, action); err != nil {
			t.Fatal(err)
		}
	}
}

func (g guarded) askForStep(asked nodelink.AgentApproval) (ownerkey.Statement, error) {
	var told nodelink.AgentOwnerAsked
	err := g.call(nodelink.MethodAgentAskStep, nodelink.AgentStepAsk{
		SessionID: asked.SessionID, Run: asked.Run, ApprovalID: asked.ID, PublicKey: g.phone.Key.Encoded(),
	}, &told)
	if err == nil && told.Statement == nil {
		err = errors.New("the computer does not know the key")
	}
	if err != nil {
		return ownerkey.Statement{}, err
	}
	return *told.Statement, nil
}

func (g guarded) sign(asked nodelink.AgentApproval, signature []byte) error {
	return g.call(nodelink.MethodAgentSignStep, nodelink.AgentSignStep{SessionID: asked.SessionID, Run: asked.Run, ApprovalID: asked.ID, Signature: signature}, nil)
}

func (g guarded) signsEach(t *testing.T) {
	t.Helper()
	g.answerWith(func(asked nodelink.AgentApproval) nodelink.AgentDecision {
		if len(asked.Dangers) == 0 {
			return nodelink.AgentDecision{Allowed: true}
		}
		statement, err := g.askForStep(asked)
		if err == nil {
			err = g.sign(asked, g.phone.Sign(t, statement))
		}
		if err != nil {
			t.Errorf("sign the step: %v", err)
		}
		return nodelink.AgentDecision{Allowed: true}
	})
}

func (g guarded) startWith(provider, policy, script string) (id, folder string) {
	folder = g.computer.Folder("app")
	request := g.requestThatAsks(provider, folder, script)
	request.ApprovalPolicy = policy
	return g.start(request), folder
}

func TestADangerousStepRunsOnlyWithASignature(t *testing.T) {
	t.Parallel()
	for _, provider := range names {
		for _, policy := range []string{policyAsk, policyEdit, policyAuto} {
			t.Run(provider+" "+policy, func(t *testing.T) {
				t.Parallel()
				g := guardedBench(t, ownerkey.DangerousStep)
				g.signsEach(t)
				id, folder := g.startWith(provider, policy, asRoot+"\nsay done")
				g.waitForMessage(id, "done")
				asked := g.hub.requests()
				if len(asked) != 1 || !slices.Equal(asked[0].Dangers, []string{"becomes_root"}) || asked[0].Repeatable || asked[0].Command != nil {
					t.Fatalf("the hub was asked %+v", asked)
				}
				if !agenttest.Used(t, folder, "Bash") {
					t.Fatal("the signed step did not run")
				}
			})
			t.Run(provider+" "+policy+" without a signature", func(t *testing.T) {
				t.Parallel()
				g := guardedBench(t, ownerkey.DangerousStep)
				g.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision {
					return nodelink.AgentDecision{Allowed: true, ForSession: true}
				})
				id, folder := g.startWith(provider, policy, asRoot+"\nsay done")
				g.waitForMessage(id, "done")
				if len(g.hub.requests()) != 1 || agenttest.Used(t, folder, "Bash") {
					t.Fatalf("a yes without a signature ran the step: %+v", g.hub.requests())
				}
			})
		}
	}
}

func TestWithoutTheProtectionNothingChanges(t *testing.T) {
	t.Parallel()
	for _, provider := range names {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			g := guardedBench(t, ownerkey.WithoutChecks)
			g.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
			id, folder := g.startWith(provider, policyAsk, "settings\n"+asRoot+"\n"+notReadable+"\nsay done")
			g.waitForMessage(id, "done")
			for _, asked := range g.hub.requests() {
				if len(asked.Dangers) > 0 {
					t.Errorf("the request names %q", asked.Dangers)
				}
			}
			if len(g.hub.requests()) != 2 || !agenttest.Used(t, folder, "Bash") {
				t.Fatalf("the hub was asked %+v", g.hub.requests())
			}
		})
	}
}

func TestASignatureCountsForOneStep(t *testing.T) {
	t.Parallel()
	g := guardedBench(t, ownerkey.DangerousStep)
	answers := g.answersLater()
	id, folder := g.startWith(claudeName, policyAsk, asRoot+"\nsay first\n"+strings.Replace(asRoot, "install", "remove", 1)+"\nsay done")
	first := g.waitForRequests(1)[0]
	if err := g.sign(first, nil); !errors.Is(err, errAskedTooLate) {
		t.Fatalf("without a question: %v", err)
	}
	ask := func(asked nodelink.AgentApproval) ownerkey.Statement {
		statement, err := g.askForStep(asked)
		if err != nil {
			t.Fatal(err)
		}
		return statement
	}
	statement := ask(first)
	if statement.Action != ownerkey.DangerousStep || statement.Subject != first.ID || statement.Computer != "nDESK1CNTRL" ||
		!strings.Contains(statement.About, "In the folder app: ") || !strings.Contains(statement.About, "sudo make install") {
		t.Fatalf("the statement is %+v", statement)
	}
	statement.About = "Read one file."
	if err := g.sign(first, g.phone.Sign(t, statement)); !errors.Is(err, errBadSignature) {
		t.Fatalf("other words were accepted: %v", err)
	}
	if err := g.sign(first, ownerkeytest.NewPhone(t).Sign(t, ask(first))); !errors.Is(err, errBadSignature) {
		t.Fatalf("another key was accepted: %v", err)
	}
	signature := g.phone.Sign(t, ask(first))
	if err := g.sign(first, signature); err != nil {
		t.Fatal(err)
	}
	answers <- nodelink.AgentDecision{Allowed: true}
	g.waitForMessage(id, "first")
	if !agenttest.Used(t, folder, "Bash") {
		t.Fatal("the signed step did not run")
	}
	if _, err := g.askForStep(first); !errors.Is(err, errNoStep) {
		t.Fatalf("a step that is over: %v", err)
	}
	second := g.waitForRequests(2)[1]
	if err := g.sign(second, signature); err == nil {
		t.Fatal("the signature counted for another step")
	}
	answers <- nodelink.AgentDecision{Allowed: false}
	g.waitForMessage(id, "done")
}

func TestACommandThatCannotBeReadIsRefusedWithAdvice(t *testing.T) {
	t.Parallel()
	for _, provider := range names {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			g := guardedBench(t, ownerkey.DangerousStep)
			id, folder := g.startWith(provider, policyAsk, notReadable+"\nsay done")
			g.waitForMessage(id, "done")
			told := slices.ContainsFunc(g.hub.received(id), func(event nodelink.AgentEvent) bool { return event.Detail == refusedDetail })
			if len(g.hub.requests()) > 0 || agenttest.Used(t, folder, "Bash") || !told {
				t.Fatalf("the hub was asked %+v and the session told so: %t", g.hub.requests(), told)
			}
		})
	}
}

func TestWithoutChecksADangerousStepStillAsks(t *testing.T) {
	t.Parallel()
	for _, provider := range names {
		for _, policy := range []string{policyEdit, policyAuto} {
			t.Run(provider+" "+policy, func(t *testing.T) {
				t.Parallel()
				g := guardedBench(t, ownerkey.WithoutChecks, ownerkey.DangerousStep)
				g.signsEach(t)
				id, folder := g.startWith(provider, policy, "say hi")
				g.waitForRests(id, 1)
				asked, err := g.askOwner(id, g.phone)
				if err != nil || asked.Statement == nil || !strings.HasSuffix(asked.Statement.About, "Only dangerous steps still ask for your fingerprint.") {
					t.Fatalf("the owner was asked %+v: %v", asked, err)
				}
				if err := g.skipChecks(id, g.phone.Sign(t, *asked.Statement)); err != nil {
					t.Fatal(err)
				}
				g.say(id, risky+"\n"+asRoot+"\nsay done")
				g.waitForMessage(id, "done")
				if requests := g.hub.requests(); len(requests) != 1 || len(requests[0].Dangers) != 1 || !agenttest.Used(t, folder, "Deploy") {
					t.Fatalf("the hub was asked %+v", requests)
				}
			})
		}
	}
}

func TestAnOldYesToEverythingEndsWithTheProtection(t *testing.T) {
	t.Parallel()
	g := guardedBench(t, ownerkey.WithoutChecks)
	id, _ := g.startWith(claudeName, policyAsk, "say hi")
	g.waitForRests(id, 1)
	asked, err := g.askOwner(id, g.phone)
	if err != nil || asked.Statement == nil || strings.Contains(asked.Statement.About, "dangerous") {
		t.Fatalf("the owner was asked %+v: %v", asked, err)
	}
	g.allow(t, ownerkey.DangerousStep)
	if err := g.skipChecks(id, g.phone.Sign(t, *asked.Statement)); !errors.Is(err, errGuardedSince) {
		t.Fatalf("an old question counted: %v", err)
	}
	if err := ownerkeytest.Place(g.folder, ownerkeytest.Administrator).Forget(ownerkey.DangerousStep); err != nil {
		t.Fatal(err)
	}
	g.letSkip(id, g.phone)
	g.allow(t, ownerkey.DangerousStep)
	g.say(id, harmless)
	if requests := g.waitForRequests(1); requests[0].Tool != "Bash" || len(requests[0].Dangers) > 0 {
		t.Fatalf("the hub was asked %+v", requests)
	}
	g.waitForChecks(id, guardEndsSkipping)
}

func TestCodexWorksInEditOnAProtectedComputer(t *testing.T) {
	t.Parallel()
	g := guardedBench(t, ownerkey.DangerousStep)
	id, _ := g.startWith(codexName, policyAuto, "settings\nsay done")
	g.waitForMessage(id, "  on-request workspace-write")
	g.waitForMessage(id, "done")
	g.wantActing(id, nodelink.AgentActing{Policy: policyEdit, Because: nodelink.AgentGuardsSteps})
}

func TestAnOpenPlanRefusesADangerousStepWithoutAQuestion(t *testing.T) {
	t.Parallel()
	g := guardedBench(t, ownerkey.DangerousStep)
	folder := g.computer.Folder("plans")
	request := g.requestToPlan(claudeName, folder, policyEdit)
	request.Prompt = asRoot + "\nsay looked"
	id := g.start(request)
	g.waitForMessage(id, "looked")
	if len(g.hub.requests()) > 0 || agenttest.Used(t, folder, "Bash") {
		t.Fatalf("the hub was asked %+v", g.hub.requests())
	}
}

func TestTheComputerSaysWhetherItProtectsSteps(t *testing.T) {
	t.Parallel()
	ask := func(g guarded, key []byte) (told nodelink.AgentStepGuard) {
		if err := g.call(nodelink.MethodAgentStepGuard, nodelink.AgentStepGuardAsk{PublicKey: key}, &told); err != nil || told.Program == "" {
			t.Fatalf("%+v: %v", told, err)
		}
		return told
	}
	g := guardedBench(t)
	if told := ask(g, g.phone.Key.Encoded()); told.IsOn || told.KnowsKey {
		t.Errorf("without a key: %+v", told)
	}
	g.allow(t, ownerkey.DangerousStep)
	if told := ask(g, g.phone.Key.Encoded()); !told.IsOn || !told.KnowsKey {
		t.Errorf("with the key of the phone: %+v", told)
	}
	if told := ask(g, ownerkeytest.NewPhone(t).Key.Encoded()); !told.IsOn || told.KnowsKey {
		t.Errorf("with another key: %+v", told)
	}
}
