//go:build darwin || linux

package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/skills"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	recite    = "skills"
	noneGiven = "no skills"
	secret    = "secret-plan"
)

func (b *bench) shelves() []string {
	b.t.Helper()
	entries, err := os.ReadDir(filepath.Join(b.executor.stateDirectory, "skills"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		b.t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (b *bench) reciteWithout(provider string, off ...string) nodelink.AgentStart {
	b.t.Helper()
	request := b.request(provider, b.computer.Folder("app"), recite)
	request.SkillsOff = off
	b.start(request)
	return request
}

func (b *bench) wantSaid(sessionID, text string) {
	b.t.Helper()
	b.waitFor(sessionID, "the words "+text, func(event nodelink.AgentEvent) bool { return event.Kind == "message" && event.Text == text })
}

func (b *bench) stop(sessionID string) {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: sessionID, Run: 1}, nil); err != nil {
		b.t.Fatal(err)
	}
	b.waitForState(sessionID, stateStopped)
}

func (b *bench) list(off ...string) nodelink.AgentSkills {
	b.t.Helper()
	var answer nodelink.AgentSkills
	if err := b.call(nodelink.MethodAgentSkills, nodelink.AgentSkillsWanted{Off: off}, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func TestCodexKnowsTheSkillsThatAreOn(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Skill("tidy")
	b.computer.Skill(secret)
	b.computer.Skill("mine", "description: a", "disable-model-invocation: true")
	first := b.reciteWithout(codexName)
	second := b.reciteWithout(codexName, secret)
	b.wantSaid(first.SessionID, secret+" tidy")
	b.wantSaid(second.SessionID, "tidy")
	if len(b.shelves()) != 2 {
		t.Fatalf("two different choices have the folders %q", b.shelves())
	}
	b.stop(second.SessionID)
	agenttest.Eventually(t, "one folder is left", func() bool { return len(b.shelves()) == 1 })
	before := b.shelves()
	b.stop(first.SessionID)
	agenttest.Eventually(t, "no folder is left", func() bool { return len(b.shelves()) == 0 })
	resumed := first
	resumed.Run = 2
	for _, event := range b.hub.received(first.SessionID) {
		resumed.LastEvent = event.Number
		if event.ResumeToken != "" {
			resumed.ResumeToken = event.ResumeToken
		}
	}
	if resumed.ResumeToken == "" {
		t.Fatal("the session cannot be resumed")
	}
	b.start(resumed)
	b.waitFor(first.SessionID, "the skills again", func(event nodelink.AgentEvent) bool {
		return event.Run == 2 && event.Text == secret+" tidy"
	})
	if !slices.Equal(b.shelves(), before) {
		t.Fatalf("the resumed session has the folder %q, before it was %q", b.shelves(), before)
	}
	if strings.Contains(b.log.String(), secret) {
		t.Fatal("the log names a skill")
	}
}

func TestASkillCanGoWhileASessionRuns(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Skill("tidy")
	gone := b.computer.Skill("short")
	session := b.reciteWithout(codexName)
	b.wantSaid(session.SessionID, "short tidy")
	b.waitForState(session.SessionID, stateIdle)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: session.SessionID, Run: 1, Text: recite}, nil); err != nil {
		t.Fatal(err)
	}
	b.wantSaid(session.SessionID, "tidy")
	later := b.reciteWithout(codexName)
	b.wantSaid(later.SessionID, "tidy")
	if len(b.shelves()) != 2 {
		t.Fatalf("the folders are %q", b.shelves())
	}
}

func TestAnOlderCodexGoesOnWithoutSkills(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Skill(secret)
	b.computer.MakeCodexOlder()
	session := b.reciteWithout(codexName)
	b.wantSaid(session.SessionID, noneGiven)
	b.waitForState(session.SessionID, stateIdle)
	log := b.log.String()
	if told := strings.Count(log, "goes on without the skills"); told != 1 || strings.Contains(log, secret) || strings.Contains(log, giveSkills) {
		t.Fatalf("the log tells it %d times: %s", told, log)
	}
	if answer := b.list(); answer.Obstacle != nodelink.SkillsNeedNewerCodex || len(answer.Skills) != 0 {
		t.Fatalf("the skills are %+v", answer)
	}
	if found, err := b.commandsIn(codexName, b.computer.Folder("app")); err != nil || len(found) != 3 {
		t.Fatalf("the commands are %+v, %v", found, err)
	}
}

func TestSessionsThatGetNoSkills(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Skill("tidy")
	b.wantSaid(b.reciteWithout(claudeName).SessionID, noneGiven)
	b.wantSaid(b.reciteWithout(codexName, "tidy").SessionID, noneGiven)
	if len(b.shelves()) != 0 || strings.Contains(b.log.String(), "without the skills") {
		t.Fatalf("the folders are %q, the log is %s", b.shelves(), b.log.String())
	}
}

func TestSkillsNeverStopASession(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) {
		executor.skillPlaces = func() (skills.Places, error) { return skills.Places{}, errors.New("no home at /" + secret) }
	})
	b.wantSaid(b.reciteWithout(codexName).SessionID, noneGiven)
	if answer := b.list(); answer.Obstacle != nodelink.SkillsCannotBeRead {
		t.Fatalf("the skills are %+v", answer)
	}
	b.executor.skillPlaces = func() (skills.Places, error) { return skills.PlacesIn(b.computer.Home), nil }
	b.executor.skillShelf = nil
	b.computer.Skill("tidy")
	b.wantSaid(b.reciteWithout(codexName).SessionID, "tidy")
}

func TestTheListOfSkills(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if answer := b.list(); answer.Obstacle != "" || len(answer.Skills) != 0 || !answer.Complete {
		t.Fatalf("without skills the answer is %+v", answer)
	}
	b.computer.Skill("tidy", "name: tidy", "description: \"Tidies\\u202E up "+strings.Repeat("a", 2*nodelink.LongestSkillAbout)+"\"", "hooks: {Stop: [a]}")
	b.computer.Skill("quick")
	b.computer.Skill("silent", "name: silent")
	answer := b.list("quick")
	if len(answer.Skills) != 3 {
		t.Fatalf("the answer is %+v", answer)
	}
	quick, silent, tidy := answer.Skills[0], answer.Skills[1], answer.Skills[2]
	if quick.On || quick.LeftOut != "" || quick.About != "About quick" || quick.Bytes == 0 || quick.Tokens == 0 {
		t.Errorf("quick is %+v", quick)
	}
	if silent.On || silent.LeftOut != string(skills.NoDescription) {
		t.Errorf("silent is %+v", silent)
	}
	if !tidy.On || !tidy.Hooks || tidy.Scripts || len([]rune(tidy.About)) != nodelink.LongestSkillAbout || strings.Contains(tidy.About, "\u202e") {
		t.Errorf("tidy is %+v", tidy)
	}
	tooMany := make([]string, nodelink.MostSkillsTurnedOff+1)
	if err := b.call(nodelink.MethodAgentSkills, nodelink.AgentSkillsWanted{Off: tooMany}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("too long a choice: %v", err)
	}
	b.executor.locate = func(context.Context, string) (string, error) { return "", errNotInstalled }
	if answer := b.list(); answer.Obstacle != nodelink.SkillsWithoutCodex {
		t.Errorf("without codex the answer is %+v", answer)
	}
	b.executor.locate = func(context.Context, string) (string, error) { return "", errors.New("the path is wrong") }
	if err := b.call(nodelink.MethodAgentSkills, nodelink.AgentSkillsWanted{}, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("a wrong path of codex: %v", err)
	}
}

func TestTheOwnerCanCallTheSkillsOfCodexByName(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Skill("tidy")
	b.computer.Skill("quick")
	var answer nodelink.AgentCommands
	wanted := nodelink.AgentCommandsWanted{Provider: codexName, Directory: b.computer.Folder("app"), SkillsOff: []string{"quick"}}
	if err := b.call(nodelink.MethodAgentCommands, wanted, &answer); err != nil {
		t.Fatal(err)
	}
	offers := func(insert string) bool {
		return slices.ContainsFunc(answer.Commands, func(command nodelink.AgentCommand) bool { return command.Insert == insert })
	}
	if !offers("$tidy") || offers("$quick") || len(b.shelves()) != 0 {
		t.Fatalf("the commands are %+v, the folders are %q", answer.Commands, b.shelves())
	}
}

func TestCodexLearnsItsSkillsBeforeItsThread(t *testing.T) {
	t.Parallel()
	for answer, wantRefused := range map[string]int{
		`{"id":2,"result":{}}`: 0,
		`{"id":2,"error":{"code":-32600,"message":"unknown variant"}}`: 1,
	} {
		refused := 0
		given := givenSkills{folders: []string{"/state/skills/a"}, giveBack: func() {}, refused: func() { refused++ }}
		b := converseWithCodex(t, run{policy: policyEdit, directory: "/work", resumeToken: "thr", skills: given})
		b.want(`"method":"initialize"`)
		b.receive(`{"id":1,"result":{}}`)
		b.want(`"method":"initialized"`)
		b.want(`"method":"`+giveSkills+`"`, `"extraRoots":["/state/skills/a"]`)
		b.wantSilence()
		b.receive(answer)
		b.want(`"method":"thread/resume"`, `"threadId":"thr"`)
		b.wantSilence()
		if refused != wantRefused {
			t.Errorf("after %s it was told %d times that codex refused", answer, refused)
		}
	}
}
