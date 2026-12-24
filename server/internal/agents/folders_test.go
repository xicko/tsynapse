package agents

import (
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) startIn(directory, model string) {
	b.t.Helper()
	chosen := target(workshop)
	chosen["directory"], chosen["model"] = directory, model
	b.start(chosen)
}

func (b *bench) folders() AgentFolderList {
	b.t.Helper()
	response := b.phone.Get("/agent-folders?nodeId=" + workshop)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentFolderList](b.t, response.Body.Bytes())
}

func pathsOf(list AgentFolderList) []string {
	var paths []string
	for _, folder := range list.Items {
		paths = append(paths, folder.Path)
	}
	return paths
}

func TestFoldersOfAComputerAreMixedWithThoseOfEarlierSessions(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	now := b.clock.read()
	b.startIn("/work/notes", "")
	b.startIn("/elsewhere", "")
	b.startIn("/workshop", "")
	b.clock.advance(time.Hour)
	b.startIn("/work/old", "")
	b.node.startErr = func(string) error { return nodelink.Errorf(nodelink.CodeInvalid, "no such folder") }
	b.startIn("/work/typo", "")
	b.fixture.Nodes.Handlers[nodelink.MethodAgentFolders] = func(string, any) (any, error) {
		return nodelink.AgentFolders{Roots: []string{"/work"}, Complete: true, Folders: []nodelink.AgentFolder{
			{Path: "/work/new", ChangedAt: now.Add(2 * time.Hour)}, {Path: "/work/old", ChangedAt: now.Add(-time.Hour)}, {Path: "/work/stale", ChangedAt: now.Add(-2 * time.Hour)},
		}}, nil
	}
	list := b.folders()
	if want := []string{"/work/new", "/work/old", "/work/notes", "/work/stale"}; !list.Complete || !slices.Equal(pathsOf(list), want) {
		t.Fatalf("the folders are %q, want %q", pathsOf(list), want)
	}
	if old := list.Items[1]; old.UsedAt == nil || old.ChangedAt == nil || list.Items[2].ChangedAt != nil {
		t.Fatalf("the folders do not say when they were used: %+v", list.Items)
	}
}

func TestAnOlderComputerStillNamesTheFoldersThatWereUsed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.startIn("/work/app", "")
	b.fixture.Nodes.Handlers[nodelink.MethodAgentFolders] = func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.folders is not supported here")
	}
	if list := b.folders(); list.Complete || !slices.Equal(pathsOf(list), []string{"/work/app"}) {
		t.Fatalf("the folders are %+v", list)
	}
	delete(b.fixture.Nodes.Handlers, nodelink.MethodAgentFolders)
	coretest.WantStatus(t, b.phone.Get("/agent-folders?nodeId="+workshop).Code, http.StatusServiceUnavailable)
	coretest.WantStatus(t, b.phone.Get("/agent-folders").Code, http.StatusUnprocessableEntity)
}

func TestModelsThatWereUsedAreOfferedAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.startIn("/work/app", "claude-special-1")
	b.startIn("/work/app", "opus")
	b.node.startErr = func(string) error { return nodelink.Errorf(nodelink.CodeInvalid, "no such model") }
	b.startIn("/work/app", "opsu")
	b.linked(workshop)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(string, any) (any, error) {
		return nodelink.AgentProviders{Roots: []string{"/work"}, Providers: []nodelink.AgentProvider{
			{Name: "claude", Version: "2", Models: []nodelink.AgentModel{{ID: "opus", Name: "Opus"}, {ID: "haiku"}}}, {Name: "codex", Version: "1"},
		}}, nil
	}
	list := coretest.Decode[AgentProviderList](t, b.phone.Get("/agent-providers").Body.Bytes()).Items
	want := []AgentModel{{ID: "opus", Name: "Opus"}, {ID: "haiku", Name: "haiku"}, {ID: "claude-special-1", Name: "claude-special-1"}}
	if len(list) != 2 || !reflect.DeepEqual(list[0].Models, want) || len(list[1].Models) != 0 {
		t.Fatalf("the models are %+v", list)
	}
}
