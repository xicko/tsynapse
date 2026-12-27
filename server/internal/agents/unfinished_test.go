package agents

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) unfinished() UnfinishedCodeList {
	b.t.Helper()
	response := b.phone.Get("/unfinished-code?nodeId=" + workshop)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != privateAnswer {
		b.t.Errorf("the answer may be kept: %q", kept)
	}
	return coretest.Decode[UnfinishedCodeList](b.t, response.Body.Bytes())
}

func TestUnfinishedCodeComesFromTheNode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.startAt(workshop, "/work/shop")
	b.clock.advance(time.Minute)
	newest := b.startAt(workshop, "/work/shop")
	two, odd := int64(2), int64(-1)
	at := b.clock.read().Add(-time.Hour).UTC()
	b.answerWith(nodelink.MethodAgentUnfinished, nodelink.AgentUnfinished{
		Complete: true, MoreBranches: 3, Unread: []string{"/work/broken"},
		Work: []nodelink.AgentUnfinishedWork{
			{Repository: "/work/shop", Folder: "/work/shop", Branch: "secret-cart", HasRemote: true, Files: &two, Commits: &odd, ChangedAt: at},
			{Repository: "/work/notes", Folder: "/work/notes", ChangedAt: at},
			{Repository: "/work/shop", Branch: "old", HasRemote: true, WasPushed: true, Commits: &two, ChangedAt: at, PushedAs: "unfinished/old-1a2b3c4d", LeftOut: 1},
		},
	}, nil)
	none := int64(0)
	wanted := UnfinishedCodeList{
		Complete: true, MoreBranches: 3, Unread: []string{"/work/broken"},
		Items: []UnfinishedCode{
			{Repository: "/work/shop", Folder: "/work/shop", Branch: "secret-cart", HasRemote: true, Files: &two, Commits: &none, ChangedAt: at, SessionID: newest.ID},
			{Repository: "/work/notes", Folder: "/work/notes", ChangedAt: at},
			{Repository: "/work/shop", Branch: "old", HasRemote: true, WasPushed: true, Commits: &two, ChangedAt: at, PushedAs: "unfinished/old-1a2b3c4d", LeftOut: 1},
		},
	}
	if shown := b.unfinished(); !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v, not %+v", shown, wanted)
	}
	if b.tableCount("secret-cart") != 0 {
		t.Error("the hub stores the names of branches")
	}
}

func TestAComputerThatCannotLookForUnfinishedCodeSaysWhy(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerWith(nodelink.MethodAgentUnfinished, nodelink.AgentUnfinished{Obstacle: "something new", Complete: true}, nil)
	if shown := b.unfinished(); shown.Obstacle != nodelink.ObstacleUnreadable || shown.Complete || shown.Items == nil || shown.Unread == nil {
		t.Fatalf("the phone received %+v", shown)
	}
	b.answerWith(nodelink.MethodAgentUnfinished, nodelink.AgentUnfinished{Complete: true, Work: []nodelink.AgentUnfinishedWork{{Repository: "/" + strings.Repeat("a", folderLimit)}}}, nil)
	if shown := b.unfinished(); shown.Complete || len(shown.Items) != 0 {
		t.Fatalf("with a path that is too long the phone received %+v", shown)
	}
	b.answerWith(nodelink.MethodAgentUnfinished, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	response := b.phone.Get("/unfinished-code?nodeId=" + workshop)
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode {
		t.Fatalf("an older node is a problem of the type %q", problem.Type)
	}
}
