package agents

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var builtTree = map[string]any{"nodeId": workshop, "folder": "/work/.worktrees/a", "builds": []string{"node_modules", "target"}}

const clearBuildsPath = "/agent-leftovers/clear-builds"

func TestThePhoneSeesWhatBuildsLeft(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	many := slices.Repeat([]nodelink.AgentBuild{{Folder: "dist", SizeBytes: 1}}, nodelink.MostAgentBuilds+1)
	b.answerWith(nodelink.MethodAgentLeftovers, nodelink.AgentLeftovers{Complete: true, Worktrees: []nodelink.AgentLeftover{
		{Folder: "/work/a", Builds: []nodelink.AgentBuild{{Folder: "target", SizeBytes: 7}, {}, {Folder: strings.Repeat("a", folderLimit+1)}, {Folder: "dist", SizeBytes: -1}}},
		{Folder: "/work/b", Builds: many},
		{Folder: "/work/c"},
	}}, nil)
	shown := b.leftovers().Items
	if want := []WorktreeBuild{{Folder: "target", SizeBytes: 7}, {Folder: "dist"}}; !reflect.DeepEqual(shown[0].Builds, want) {
		t.Errorf("the builds are %+v", shown[0].Builds)
	}
	if len(shown[1].Builds) != nodelink.MostAgentBuilds || shown[2].Builds != nil {
		t.Errorf("of many there are %d, of none %v", len(shown[1].Builds), shown[2].Builds)
	}
}

func TestBuildsAreDeletedOnlyForAPersonAndNoted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerWith(nodelink.MethodAgentClearBuilds, nodelink.AgentBuildsCleared{SizeBytes: 12}, nil)
	nobody := coretest.Serve(t, b.service, identity.Caller{DeviceID: "tagged"})
	coretest.WantStatus(t, nobody.Post(clearBuildsPath, builtTree).Code, http.StatusForbidden)
	if len(*asked) != 0 {
		t.Fatal("a device without an owner reached the computer")
	}
	response := b.phone.Post(clearBuildsPath, builtTree)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if cleared := coretest.Decode[ClearedBuilds](t, response.Body.Bytes()); cleared.SizeBytes != 12 {
		t.Errorf("free are %d bytes", cleared.SizeBytes)
	}
	if want := []any{nodelink.AgentBuildsToClear{Folder: "/work/.worktrees/a", Builds: []string{"node_modules", "target"}}}; !reflect.DeepEqual(*asked, want) {
		t.Errorf("the computer was asked %+v", *asked)
	}
	if entries := b.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{{Action: clearBuildsAction, Target: workshop, Outcome: core.Succeeded}}) {
		t.Errorf("the audit log has %+v", entries)
	}
}

func TestWhyBuildsStayReachesThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	for _, one := range []struct {
		failure error
		status  int
		detail  string
	}{
		{nodelink.Errorf(nodelink.CodeInvalid, "node runs there. Nothing was deleted"), http.StatusConflict, "node runs there. Nothing was deleted"},
		{nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), http.StatusConflict, ""},
		{nodelink.ErrDisconnected, http.StatusServiceUnavailable, ""},
	} {
		b.answerWith(nodelink.MethodAgentClearBuilds, nil, one.failure)
		response := b.phone.Post(clearBuildsPath, builtTree)
		coretest.WantStatus(t, response.Code, one.status)
		if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); one.detail != "" && problem.Detail != one.detail {
			t.Errorf("the phone reads %q", problem.Detail)
		}
	}
	coretest.WantStatus(t, b.phone.Post(clearBuildsPath, map[string]any{"nodeId": workshop, "folder": "/work/a", "builds": []string{}}).Code, http.StatusUnprocessableEntity)
}
