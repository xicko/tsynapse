package agents

import (
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) holdsSkills(told nodelink.AgentSkills, failure error) *[][]string {
	var asked [][]string
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSkills] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentSkillsWanted)
		asked = append(asked, request.Off)
		return told, failure
	}
	return &asked
}

func skillsOf(nodeID string) string {
	return "/agent-skills?nodeId=" + url.QueryEscape(nodeID)
}

func (b *bench) skills(nodeID string) AgentSkillList {
	b.t.Helper()
	response := b.phone.Get(skillsOf(nodeID))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != privateAnswer {
		b.t.Fatalf("the answer may be kept: %q", kept)
	}
	return coretest.Decode[AgentSkillList](b.t, response.Body.Bytes())
}

func (b *bench) choose(nodeID string, enabled map[string]bool) int {
	b.t.Helper()
	return b.phone.Patch(skillsOf(nodeID), map[string]any{"enabled": enabled}).Code
}

func TestTheSkillsOfANode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.holdsSkills(nodelink.AgentSkills{Complete: true, Skills: []nodelink.AgentSkill{
		{ID: "tidy", Name: "tidy", About: "Tidies\n\u202eup", Bytes: 12, Scripts: true, Hooks: true, On: true, Tokens: 9},
		{ID: "quiet", Name: "quiet", Bytes: -1, IsPartial: true, LeftOut: "no_description", Tokens: -1},
		{ID: "later", Name: "later", On: true, LeftOut: "a reason of tomorrow"},
		{ID: "../up", Name: "up", On: true},
	}}, nil)
	list := b.skills(workshop)
	want := []AgentSkill{
		{ID: "tidy", Name: "tidy", About: "Tidies up", SizeBytes: 12, Scripts: true, Hooks: true, Enabled: true, Tokens: 9},
		{ID: "quiet", Name: "quiet", Partial: true, LeftOut: "no_description"},
		{ID: "later", Name: "later", LeftOut: "unreadable"},
		{ID: "../up", Name: "up", LeftOut: "name"},
	}
	if !reflect.DeepEqual(list.Items, want) || !list.Complete || list.Obstacle != "" || list.Room != 0 {
		t.Fatalf("the phone received %+v", list)
	}
}

func TestTheRoomForSkillsComesFromTheLastSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.holdsSkills(nodelink.AgentSkills{Complete: true}, nil)
	for nodeID, size := range map[string]int64{workshop: 200_000, attic: 400_000} {
		_, err := b.fixture.Dependencies.Database.Exec(t.Context(), `INSERT INTO agent_sessions (node_id, provider, directory, title, prompt, approval_policy, state, created_by, room_size)
			VALUES ($1, 'codex', '/work', '', '', 'ask', 'stopped', 'me', $2)`, nodeID, size)
		if err != nil {
			t.Fatal(err)
		}
	}
	for nodeID, want := range map[string]int64{workshop: 4_000, attic: 8_000} {
		if list := b.skills(nodeID); list.Room != want {
			t.Errorf("%s has room for %d tokens, want %d", nodeID, list.Room, want)
		}
	}
	if list := b.skills("n99"); list.Room == 0 {
		t.Error("a computer without a session has no size from another one")
	}
}

func TestTheChoiceOfSkillsReachesEverySession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.holdsSkills(nodelink.AgentSkills{Complete: true}, nil)
	coretest.WantStatus(t, b.choose(workshop, map[string]bool{"tidy": false, "secret-plan": false, "loud": true}), http.StatusNoContent)
	coretest.WantStatus(t, b.choose(attic, map[string]bool{"loud": false}), http.StatusNoContent)
	coretest.WantStatus(t, b.choose(workshop, map[string]bool{"tidy": true, "unknown": true}), http.StatusNoContent)
	b.skills(workshop)
	b.skills(attic)
	if off := [][]string{{"secret-plan"}, {"loud"}}; !reflect.DeepEqual(*asked, off) {
		t.Fatalf("the nodes were asked without %q", *asked)
	}
	b.startOne()
	if started := b.node.started[0]; !slices.Equal(started.SkillsOff, []string{"secret-plan"}) {
		t.Fatalf("the session started without %q", started.SkillsOff)
	}
	if !slices.Contains(b.fixture.Events.Published(), events.SettingsUpdated) {
		t.Fatal("the other devices do not learn of the choice")
	}
	recorded := slices.DeleteFunc(b.fixture.Audit.Entries(), func(entry coretest.AuditEntry) bool { return entry.Action != skillsAction })
	want := []coretest.AuditEntry{
		{Action: skillsAction, Target: workshop, Outcome: core.Succeeded}, {Action: skillsAction, Target: attic, Outcome: core.Succeeded},
		{Action: skillsAction, Target: workshop, Outcome: core.Succeeded},
	}
	if !slices.Equal(recorded, want) {
		t.Fatalf("the record says %+v", recorded)
	}
}

func TestAChoiceOfSkillsThatIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	for _, id := range []string{"", ".", "..", ".hidden", "a/b", `a\b`, "a\x00", "a\u202eb", strings.Repeat("a", nodelink.LongestSkillID+1)} {
		coretest.WantStatus(t, b.choose(workshop, map[string]bool{id: false}), http.StatusUnprocessableEntity)
	}
	coretest.WantStatus(t, b.choose(workshop, map[string]bool{}), http.StatusUnprocessableEntity)
	for round := range 3 {
		many := map[string]bool{}
		for number := range mostSkills {
			many[strings.Repeat("a", round+1)+strings.Repeat("b", number%100)+strings.Repeat("c", number/100)] = false
		}
		want := http.StatusNoContent
		if round*mostSkills >= nodelink.MostSkillsTurnedOff {
			want = http.StatusConflict
		}
		coretest.WantStatus(t, b.choose(workshop, many), want)
	}
	asked := b.holdsSkills(nodelink.AgentSkills{Complete: true}, nil)
	b.skills(workshop)
	if len((*asked)[0]) != nodelink.MostSkillsTurnedOff {
		t.Fatalf("%d skills are off", len((*asked)[0]))
	}
}

func TestANodeThatCannotTellItsSkills(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.holdsSkills(nodelink.AgentSkills{}, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	response := b.phone.Get(skillsOf(workshop))
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if !strings.Contains(response.Body.String(), olderNode) {
		t.Fatalf("an older node answers %s", response.Body)
	}
	b.holdsSkills(nodelink.AgentSkills{}, nodelink.ErrDisconnected)
	coretest.WantStatus(t, b.phone.Get(skillsOf(workshop)).Code, http.StatusServiceUnavailable)
	b.holdsSkills(nodelink.AgentSkills{Obstacle: "something new", Skills: make([]nodelink.AgentSkill, mostSkills+1), Complete: true}, nil)
	if list := b.skills(workshop); list.Obstacle != nodelink.SkillsCannotBeRead || len(list.Items) != mostSkills || list.Complete {
		t.Fatalf("the phone received %d skills, %q, %v", len(list.Items), list.Obstacle, list.Complete)
	}
}
