package agents

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type merging struct {
	*bench

	path  string
	place map[string]any
	pull  *nodelink.AgentWholePullRequest
	asked map[string]*[]any
}

func newMerging(t *testing.T) *merging {
	t.Helper()
	b := newBench(t)
	path, _ := b.onGitHub("")
	return b.caringFor(path, "laptop", "/laptop/app")
}

func (b *bench) caringFor(path, nodeID, directory string) *merging {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Put("/agent-github-changes/"+nodeID, map[string]any{"allowed": true}).Code, http.StatusNoContent)
	none := int64(0)
	m := &merging{bench: b, path: path, place: map[string]any{"nodeId": nodeID, "directory": directory}, pull: &nodelink.AgentWholePullRequest{
		AgentOpenPullRequest: nodelink.AgentOpenPullRequest{
			AgentPullRequest: nodelink.AgentPullRequest{Number: 12, Title: "Fix the cart", URL: "https://github.com/team/app/pull/12", State: "open", Base: "main", Passed: 1, Running: 1},
			Branch:           "fix/cart", ChangedAt: b.clock.read().Add(-time.Hour),
		},
		Head: "abc", Merge: nodelink.AgentMerge{Method: "squash", OpenDiscussions: &none},
	}}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentPullRequest] = func(string, any) (any, error) {
		shown := *m.pull
		return nodelink.AgentPullRequestRead{PullRequest: &shown}, nil
	}
	m.asked = map[string]*[]any{}
	for _, method := range []string{nodelink.MethodAgentMergePullRequest, nodelink.MethodAgentMergeLater, nodelink.MethodAgentMergeNever} {
		m.gitHubSays(method, nodelink.AgentPullRequestDone{}, nil)
	}
	return m
}

func (m *merging) gitHubSays(method string, done nodelink.AgentPullRequestDone, failure error) {
	m.asked[method] = m.answerWith(method, done, failure)
}

func (m *merging) merges() []any { return *m.asked[nodelink.MethodAgentMergePullRequest] }

func (m *merging) turnOn() {
	m.t.Helper()
	wish := maps.Clone(m.place)
	wish["head"], wish["method"] = m.pull.Head, "squash"
	response := m.phone.Put(m.path+"/merge-when-ready", wish)
	coretest.WantStatus(m.t, response.Code, http.StatusOK)
	if done := coretest.Decode[AgentPullRequestDone](m.t, response.Body.Bytes()); done.Hindrance != "" {
		m.t.Fatalf("it was not turned on: %+v", done)
	}
}

func (m *merging) shown() *AgentMergeWhenReady {
	m.t.Helper()
	response := m.phone.Get(m.path)
	coretest.WantStatus(m.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentPullRequestAnswer](m.t, response.Body.Bytes()).MergeWhenReady
}

func (m *merging) after(step time.Duration) {
	m.t.Helper()
	m.clock.advance(step)
	if _, _, err := m.service.mergeWhatIsReady(m.t.Context()); err != nil {
		m.t.Fatal(err)
	}
}

func (m *merging) told() []string {
	var told []string
	for _, message := range m.fixture.Push.Sent() {
		if message.Data["pullRequest"] == "12" && message.OnComputers && message.OnlyPushed {
			told = append(told, message.Body.String())
		}
	}
	return told
}

func (m *merging) wantEnd(body string) {
	m.t.Helper()
	m.after(time.Hour)
	told := m.told()
	if !slices.Equal(told, []string{body}) {
		m.t.Fatalf("the owner hears %q", told)
	}
	if shown := m.shown(); shown != nil && shown.On {
		m.t.Fatalf("it is still on: %+v", shown)
	}
}

func TestAPullRequestIsMergedOnceItIsReady(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	if shown := m.shown(); shown == nil || *shown != (AgentMergeWhenReady{WaitsFor: "checks_running"}) {
		t.Fatalf("before, the page shows %+v", shown)
	}
	m.turnOn()
	m.after(time.Second)
	shown := m.shown()
	if shown == nil || !shown.On || shown.By != "phone" || shown.Since == nil || shown.AtGitHub {
		t.Fatalf("the page shows %+v", shown)
	}
	m.pull.Running, m.pull.Passed, m.pull.Head, m.pull.ChangedAt = 0, 2, "def", m.clock.read()
	m.after(looksSoon - time.Second)
	if len(m.merges()) > 0 {
		t.Fatal("it was merged right after a push")
	}
	m.after(looksSoon)
	wanted := nodelink.AgentMergeAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: "/laptop/app", Number: 12}, Head: "def", Method: "squash"}
	if !slices.Equal(m.merges(), []any{wanted}) {
		t.Fatalf("the computer was asked %+v", m.merges())
	}
	if last := m.lastAudit(); last.Action != mergeAction || last.Outcome != core.Succeeded {
		t.Fatalf("the audit log ends with %+v", last)
	}
	m.wantEnd("Merged into main")
	if len(m.merges()) != 1 {
		t.Fatalf("it was merged %d times", len(m.merges()))
	}
}

func TestAMergeWaitsWhileSomethingIsMissing(t *testing.T) {
	t.Parallel()
	one := int64(1)
	at := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	for wanted, changes := range map[string][]func(found *nodelink.AgentWholePullRequest){
		"":               {func(*nodelink.AgentWholePullRequest) {}, func(found *nodelink.AgentWholePullRequest) { found.ChangedAt = at.Add(-time.Minute) }},
		"draft":          {func(found *nodelink.AgentWholePullRequest) { found.Merge.Hindrance = "draft" }},
		"conflicts":      {func(found *nodelink.AgentWholePullRequest) { found.Merge.Hindrance, found.Failed = "conflicts", 1 }},
		"checks_failed":  {func(found *nodelink.AgentWholePullRequest) { found.Failed, found.Running = 1, 1 }},
		"checks_running": {func(found *nodelink.AgentWholePullRequest) { found.Running, found.Merge.Hindrance = 1, "blocked" }},
		"review": {func(found *nodelink.AgentWholePullRequest) { found.Merge.AskedReviews = 1 }, func(found *nodelink.AgentWholePullRequest) {
			found.Review, found.Merge.Hindrance = "required", "blocked"
		}},
		"discussions": {func(found *nodelink.AgentWholePullRequest) { found.Merge.OpenDiscussions = &one }},
		"behind":      {func(found *nodelink.AgentWholePullRequest) { found.Merge.Hindrance = "behind" }},
		"blocked":     {func(found *nodelink.AgentWholePullRequest) { found.Merge.Hindrance = "blocked" }},
		"unknown":     {func(found *nodelink.AgentWholePullRequest) { found.Merge.Hindrance = "of tomorrow" }},
		"quiet": {func(found *nodelink.AgentWholePullRequest) { found.ChangedAt = at.Add(-30 * time.Second) }, func(found *nodelink.AgentWholePullRequest) {
			found.Passed, found.ChangedAt = 0, at.Add(-30*time.Second)
		}},
		"checks_missing": {func(found *nodelink.AgentWholePullRequest) { found.Passed, found.Merge.AskedReviews = 0, 1 }},
		"changes_wanted": {
			func(found *nodelink.AgentWholePullRequest) { found.Review = "changes_wanted" },
			func(found *nodelink.AgentWholePullRequest) { found.Merge.ChangesWanted = 1 },
		},
	} {
		for index, change := range changes {
			none := int64(0)
			found := &nodelink.AgentWholePullRequest{
				AgentOpenPullRequest: nodelink.AgentOpenPullRequest{AgentPullRequest: nodelink.AgentPullRequest{State: "open", Passed: 1}, ChangedAt: at.Add(-time.Hour)},
				Merge:                nodelink.AgentMerge{OpenDiscussions: &none},
			}
			change(found)
			if got := waitsFor(found, 1, at); got != wanted {
				t.Errorf("%q, case %d, waits for %q", wanted, index, got)
			}
		}
	}
}

func TestAHeadWhoseChecksDoNotBeginIsNotMerged(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.turnOn()
	m.pull.Running, m.pull.Passed, m.pull.Head, m.pull.ChangedAt = 0, 0, "def", m.clock.read()
	m.after(looksLater)
	m.pull.Passed = 1
	m.after(checksGivenUp - time.Minute)
	if shown := m.shown(); len(m.merges()) > 0 || shown.WaitsFor != waitsForLateChecks {
		t.Fatalf("one of two checks came, and the page shows %+v", shown)
	}
	m.after(looksLater)
	m.wantEnd("No longer merged by itself: only 1 of 2 checks began within 30 minutes")
	if len(m.merges()) > 0 {
		t.Fatalf("the computer was asked %+v", m.merges())
	}
	m.turnOn()
	m.after(time.Second)
	if len(m.merges()) != 1 {
		t.Fatal("turned on again, it still waits for the checks of the head before")
	}
}

func TestChecksThatBeginLateAreWaitedFor(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.turnOn()
	m.pull.Running, m.pull.Passed, m.pull.Head, m.pull.ChangedAt = 0, 1, "def", m.clock.read()
	m.after(checksGivenUp - looksLater)
	m.pull.Running = 1
	m.after(looksLater)
	m.pull.Running, m.pull.Passed = 0, 2
	m.after(looksLater)
	m.wantEnd("Merged into main")
}

func TestARepositoryWithoutChecksIsMergedAfterFiveMinutes(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Running, m.pull.Passed, m.pull.ChangedAt = 0, 0, m.clock.read()
	m.turnOn()
	m.after(4 * time.Minute)
	if len(m.merges()) > 0 {
		t.Fatal("it was merged before a check could begin")
	}
	m.after(looksSoon)
	m.wantEnd("Merged into main")
}

func TestAMergeThatGitHubMayHaveIsTakenBack(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Merge.Hindrance, m.pull.Merge.MayLater = "blocked", true
	m.gitHubSays(nodelink.MethodAgentMergeLater, nodelink.AgentPullRequestDone{}, nodelink.ErrDisconnected)
	m.turnOn()
	m.after(time.Second)
	coretest.WantStatus(t, m.phone.Delete(m.path+"/merge-when-ready").Code, http.StatusNoContent)
	if taken := *m.asked[nodelink.MethodAgentMergeNever]; len(taken) != 1 {
		t.Fatalf("the answer of GitHub was lost, and it was told %+v", taken)
	}
	m.gitHubSays(nodelink.MethodAgentMergeLater, nodelink.AgentPullRequestDone{Hindrance: "refused"}, nil)
	m.gitHubSays(nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestDone{}, nodelink.ErrDisconnected)
	m.turnOn()
	m.after(time.Second)
	coretest.WantStatus(t, m.phone.Delete(m.path+"/merge-when-ready").Code, http.StatusNoContent)
}

func TestAFailedCheckTakesTheMergeBackFromGitHub(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Merge.Hindrance, m.pull.Merge.MayLater = "blocked", true
	m.turnOn()
	m.after(time.Second)
	m.pull.Merge.Later = true
	m.after(looksLater)
	if taken := *m.asked[nodelink.MethodAgentMergeNever]; len(taken) > 0 {
		t.Fatalf("while nothing failed GitHub was told %+v", taken)
	}
	m.pull.Failed, m.pull.Running = 1, 0
	m.gitHubSays(nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestDone{}, nodelink.ErrDisconnected)
	m.after(looksLater)
	if shown := m.shown(); !shown.On || shown.AtGitHub {
		t.Fatalf("the answer of GitHub was lost, and the page shows %+v", shown)
	}
	m.gitHubSays(nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestDone{}, nil)
	m.after(looksLater)
	if shown := m.shown(); !shown.On || shown.AtGitHub || shown.WaitsFor != waitsForFailed || len(*m.asked[nodelink.MethodAgentMergeNever]) != 1 {
		t.Fatalf("a check failed, and the page shows %+v", shown)
	}
	m.pull.Merge.Later = false
	m.after(looksLater)
	m.pull.Failed, m.pull.Running = 0, 1
	m.after(looksLater)
	if asked := *m.asked[nodelink.MethodAgentMergeLater]; len(asked) != 2 {
		t.Fatalf("the check runs again, and GitHub was asked %d times", len(asked))
	}
}

func TestGitHubMergesWhereTheRepositoryAllowsIt(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Merge.Hindrance, m.pull.Merge.MayLater = "blocked", true
	m.turnOn()
	m.after(time.Second)
	if asked := *m.asked[nodelink.MethodAgentMergeLater]; len(asked) != 1 {
		t.Fatalf("GitHub was asked %+v", asked)
	}
	m.pull.Merge.Later = true
	if shown := m.shown(); shown == nil || !shown.AtGitHub {
		t.Fatalf("the page shows %+v", shown)
	}
	m.pull.Running, m.pull.Merge.Hindrance = 0, ""
	m.after(looksLater)
	if len(m.merges()) > 0 {
		t.Fatal("the hub merged what GitHub merges by itself")
	}
	m.pull.State = "merged"
	m.wantEnd("Merged into main")
}

func TestAMergeAtGitHubIsTakenBackBeforeTheSwitchIsOff(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Merge.Hindrance, m.pull.Merge.MayLater = "blocked", true
	m.turnOn()
	m.after(time.Second)
	m.pull.Merge.Later = true
	m.gitHubSays(nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestDone{}, nodelink.ErrDisconnected)
	coretest.WantStatus(t, m.phone.Delete(m.path+"/merge-when-ready").Code, http.StatusServiceUnavailable)
	if shown := m.shown(); shown == nil || !shown.On {
		t.Fatalf("GitHub still merges it, and the page shows %+v", shown)
	}
	m.gitHubSays(nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestDone{}, nil)
	coretest.WantStatus(t, m.phone.Delete(m.path+"/merge-when-ready").Code, http.StatusNoContent)
	if shown := m.shown(); shown == nil || shown.On || len(*m.asked[nodelink.MethodAgentMergeNever]) != 1 {
		t.Fatalf("the page shows %+v", shown)
	}
	coretest.WantStatus(t, m.phone.Delete(m.path+"/merge-when-ready").Code, http.StatusNoContent)
}

func TestAMergeThatGitHubKeepsIsTold(t *testing.T) {
	t.Parallel()
	for told, change := range map[string]func(pull *nodelink.AgentWholePullRequest){
		"it would go into another branch now, release": func(pull *nodelink.AgentWholePullRequest) { pull.Base = "release" },
		"it has to wait, but GitHub does not turn off its automatic merge": func(pull *nodelink.AgentWholePullRequest) {
			pull.Failed, pull.Running = 1, 0
		},
	} {
		t.Run(told, func(t *testing.T) {
			t.Parallel()
			m := newMerging(t)
			m.pull.Merge.Hindrance, m.pull.Merge.MayLater = "blocked", true
			m.turnOn()
			m.after(time.Second)
			m.pull.Merge.Later = true
			m.gitHubSays(nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestDone{Hindrance: "refused"}, nil)
			change(m.pull)
			for range mostRefusals - 1 {
				m.after(looksLater)
			}
			if told := m.told(); len(told) > 0 || !m.shown().On {
				t.Fatalf("GitHub refused only twice, and the owner hears %q", told)
			}
			m.wantEnd("No longer merged by itself: " + told + ". GitHub may still merge it")
		})
	}
}

func TestAMergeByItselfStopsAndSaysWhy(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		change func(m *merging)
		told   string
	}{
		"somebody pushed to a fork": {func(m *merging) { m.pull.Fork, m.pull.Head = true, "def" }, "No longer merged by itself: something was pushed to it from another repository, so look at it again"},
		"it goes somewhere else":    {func(m *merging) { m.pull.Base = "release" }, "No longer merged by itself: it would go into another branch now, release"},
		"it was closed":             {func(m *merging) { m.pull.State = "closed" }, "Closed without a merge"},
		"somebody else merged it":   {func(m *merging) { m.pull.State = "merged" }, "Merged into main"},
		"the project got a command": {func(m *merging) { m.pull.Merge.Command = &nodelink.AgentMergeCommand{Line: "npm run merge"} }, "No longer merged by itself: the project or the repository merges in another way now"},
		"nothing happens":           {func(m *merging) { m.pull.Running = 1; m.after(waitsAtMost / 2); m.clock.advance(waitsAtMost / 2) }, "No longer merged by itself: nothing happened for 14 days"},
		"the login is gone": {func(m *merging) {
			m.fixture.Dependencies.Config.AllowedLogins = nil
			m.service.mayUse = m.fixture.Dependencies.StillAllows
		}, "No longer merged by itself: the login that turned it on may no longer use this hub"},
		"changes on GitHub are taken off": {func(m *merging) {
			coretest.WantStatus(m.t, m.phone.Put("/agent-github-changes/laptop", map[string]any{"allowed": false}).Code, http.StatusNoContent)
		}, "No longer merged by itself: changes on GitHub through laptop were turned off"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := newMerging(t)
			m.fixture.Devices.Items = append(m.fixture.Devices.Items, core.Device{ID: "laptop", Name: "laptop.example.ts.net"})
			m.turnOn()
			m.after(time.Second)
			m.pull.Running = 0
			one.change(m)
			m.after(looksLater)
			if len(m.merges()) > 0 {
				t.Fatalf("the computer was asked %+v", m.merges())
			}
			if name == "the login is gone" {
				m.service.mayUse = func(identity.Caller) bool { return true }
			}
			m.wantEnd(one.told)
		})
	}
}

func TestAComputerThatNeverComesBackEndsIt(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Merge.Hindrance, m.pull.Merge.MayLater = "blocked", true
	m.turnOn()
	m.after(time.Second)
	capable := m.fixture.Nodes.Capable
	m.fixture.Nodes.Capable = nil
	m.after(waitsAtMost - time.Minute)
	if len(m.fixture.Push.Sent()) > 0 {
		t.Fatalf("the owner hears %+v", m.fixture.Push.Sent())
	}
	m.after(time.Minute)
	m.fixture.Nodes.Capable = capable
	m.wantEnd("No longer merged by itself: a computer could not look at it for 14 days. GitHub may still merge it")
}

func TestAMergeByHandEndsTheWaitWithoutAMessage(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.turnOn()
	wish := map[string]any{"nodeId": "laptop", "directory": "/laptop/app", "head": "abc", "method": "squash"}
	coretest.WantStatus(t, m.phone.Post(m.path+"/merge", wish).Code, http.StatusOK)
	m.after(looksLater)
	if shown := m.shown(); shown.On || len(m.fixture.Push.Sent()) > 0 {
		t.Fatalf("the page shows %+v, and the owner hears %+v", shown, m.fixture.Push.Sent())
	}
}

func TestARefusalOfGitHubIsTriedAgainAndThenTold(t *testing.T) {
	t.Parallel()
	m := newMerging(t)
	m.pull.Running = 0
	m.gitHubSays(nodelink.MethodAgentMergePullRequest, nodelink.AgentPullRequestDone{Hindrance: "refused", Said: "Base branch was modified"}, nil)
	m.turnOn()
	for range mostRefusals {
		if shown := m.shown(); !shown.On {
			t.Fatal("it ended after one refusal")
		}
		m.after(looksSoon)
	}
	m.wantEnd("Not merged: GitHub refused it. Base branch was modified")
	if len(m.merges()) != mostRefusals {
		t.Fatalf("GitHub was asked %d times", len(m.merges()))
	}
}

func TestAMergeIsNotTurnedOnWhereItCannotWork(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		change    func(pull *nodelink.AgentWholePullRequest)
		status    int
		hindrance string
		isOffered bool
	}{
		"it moved":       {func(pull *nodelink.AgentWholePullRequest) { pull.Head = "new" }, http.StatusOK, "moved", true},
		"a queue merges": {func(pull *nodelink.AgentWholePullRequest) { pull.Merge.Hindrance = "queue" }, http.StatusOK, "queue", false},
		"it is merged":   {func(pull *nodelink.AgentWholePullRequest) { pull.State, pull.Merge.Hindrance = "merged", "ended" }, http.StatusOK, "ended", false},
		"a command merges": {func(pull *nodelink.AgentWholePullRequest) {
			pull.Merge.Command = &nodelink.AgentMergeCommand{Line: "npm run merge"}
		}, http.StatusConflict, "", false},
		"the computer is too old": {func(pull *nodelink.AgentWholePullRequest) { pull.Merge.OpenDiscussions = nil }, http.StatusConflict, "", false},
	} {
		m := newMerging(t)
		one.change(m.pull)
		response := m.phone.Put(m.path+"/merge-when-ready", map[string]any{"nodeId": "laptop", "directory": "/laptop/app", "head": "abc", "method": "squash"})
		if response.Code != one.status || response.Code == http.StatusOK && coretest.Decode[AgentPullRequestDone](t, response.Body.Bytes()).Hindrance != one.hindrance {
			t.Errorf("when %s, the phone received %d %s", name, response.Code, response.Body)
		}
		if shown := m.shown(); (shown != nil) != one.isOffered || shown != nil && shown.On {
			t.Errorf("when %s, the page shows %+v", name, shown)
		}
	}
}
