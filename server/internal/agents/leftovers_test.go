package agents

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) leftovers() AgentLeftoverList {
	b.t.Helper()
	response := b.phone.Get("/agent-leftovers?nodeId=" + workshop)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentLeftoverList](b.t, response.Body.Bytes())
}

func TestThePhoneSeesWhatAWorktreeHolds(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	changed := b.clock.read().UTC()
	b.answerWith(nodelink.MethodAgentLeftovers, nodelink.AgentLeftovers{Complete: true, Weighing: true, Worktrees: []nodelink.AgentLeftover{
		{Folder: "/work/a", Repository: "/work/app", Branch: "fix", ChangedAt: changed, SizeBytes: new(int64(7)), Files: 2, Commits: new(int64(1)), Ignored: []string{".env"}, IgnoredCount: 1},
		{Folder: "/work/b", Repository: "/work/app", ChangedAt: changed, Locked: true, Unread: true},
	}}, nil)
	wanted := AgentLeftoverList{Complete: true, Weighing: true, Items: []AgentLeftover{
		{Folder: "/work/a", Repository: "/work/app", Branch: "fix", ChangedAt: changed, SizeBytes: new(int64(7)), Files: 2, Commits: new(int64(1)), Ignored: []string{".env"}, IgnoredCount: 1},
		{Folder: "/work/b", Repository: "/work/app", ChangedAt: changed, Ignored: []string{}, Locked: true, Unread: true},
	}}
	if shown := b.leftovers(); !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v", shown)
	}
	if b.tableCount("/work/a") != 0 {
		t.Fatal("the hub stores the worktrees")
	}
}

func TestAWorktreeNamesTheSessionThatWorksInIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesWorktrees()
	apartID := b.start(apart())[0].ID
	belowID := b.startAt(workshop, "/work/below/server").ID
	b.startAt(workshop, "/work/be")
	b.startAt("laptop", "/work/elsewhere")
	b.answerWith(nodelink.MethodAgentLeftovers, nodelink.AgentLeftovers{Complete: true, Worktrees: []nodelink.AgentLeftover{
		{Folder: apartFolder}, {Folder: "/work/below"}, {Folder: "/work/elsewhere"}, {Folder: "/work/app/.worktrees/own"},
	}}, nil)
	sessions := func() []string {
		var ids []string
		for _, left := range b.leftovers().Items {
			ids = append(ids, left.SessionID)
		}
		return ids
	}
	if shown := sessions(); !slices.Equal(shown, []string{apartID, belowID, "", ""}) {
		t.Fatalf("the sessions are %q", shown)
	}
	event := state(1, 1, stateIdle)
	event.ResumeToken = "token"
	b.deliver(apartID, event)
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+apartID, map[string]any{"archived": true}).Code, http.StatusOK)
	if shown := sessions(); !slices.Equal(shown, []string{"", belowID, "", ""}) {
		t.Fatalf("with one in the archive the sessions are %q", shown)
	}
}

func TestWhatIsTooLongIsLeftOutAndSaid(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	many := slices.Repeat([]nodelink.AgentLeftover{{Folder: "/work/a"}}, nodelink.MostAgentLeftovers+1)
	long := []nodelink.AgentLeftover{{}, {Folder: "/" + strings.Repeat("a", folderLimit)}, {Folder: "/work/a", Branch: strings.Repeat("b", branchLimit+1)}, {Folder: "/work/a", Files: -1, Commits: new(int64(-1))}}
	for _, one := range []struct {
		told  []nodelink.AgentLeftover
		shown int
	}{{many, nodelink.MostAgentLeftovers}, {long, 1}} {
		b.answerWith(nodelink.MethodAgentLeftovers, nodelink.AgentLeftovers{Complete: true, Worktrees: one.told}, nil)
		if list := b.leftovers(); list.Complete || len(list.Items) != one.shown || list.Items[0].Files != 0 {
			t.Fatalf("%d worktrees are shown, and complete is %t", len(list.Items), list.Complete)
		}
	}
}

func TestOnlyKnownCachesOfBuildsAreShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerWith(nodelink.MethodAgentLeftovers, nodelink.AgentLeftovers{Complete: true, Caches: []nodelink.BuildCache{
		{Kind: nodelink.CacheGradle, Folder: "/" + strings.Repeat("a", folderLimit)},
		{Kind: "later", Folder: "/later"},
		{Kind: nodelink.CacheGoModules, Folder: "/modules"},
		{Kind: nodelink.CacheGoBuilds, Folder: "/builds", SizeBytes: new(int64(7))},
		{Kind: nodelink.CacheGoBuilds, Folder: "/again"},
	}}, nil)
	wanted := []BuildCache{{Kind: "go-builds", Folder: "/builds", SizeBytes: new(int64(7))}, {Kind: "go-modules", Folder: "/modules"}}
	if shown := b.leftovers().Caches; !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v", shown)
	}
}

func TestAnOlderNodeCannotLookForWorktrees(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerWith(nodelink.MethodAgentLeftovers, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	response := b.phone.Get("/agent-leftovers?nodeId=" + workshop)
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode {
		t.Fatalf("an older node is a problem of the type %q", problem.Type)
	}
	delete(b.fixture.Nodes.Handlers, nodelink.MethodAgentLeftovers)
	coretest.WantStatus(t, b.phone.Get("/agent-leftovers?nodeId="+workshop).Code, http.StatusServiceUnavailable)
}
