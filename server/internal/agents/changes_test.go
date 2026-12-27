package agents

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) answerWith(method string, answer any, failure error) *[]any {
	var mutex sync.Mutex
	var asked []any
	b.fixture.Nodes.Handlers[method] = func(_ string, parameters any) (any, error) {
		mutex.Lock()
		defer mutex.Unlock()
		asked = append(asked, parameters)
		return answer, failure
	}
	return &asked
}

func (b *bench) tableCount(text string) int {
	b.t.Helper()
	count := 0
	err := b.fixture.Dependencies.Database.QueryRow(b.t.Context(),
		`SELECT (SELECT count(*) FROM agent_sessions AS row WHERE row::text LIKE '%' || $1 || '%')
		      + (SELECT count(*) FROM agent_events AS row WHERE row::text LIKE '%' || $1 || '%')`, text).Scan(&count)
	if err != nil {
		b.t.Fatal(err)
	}
	return count
}

func TestTheChangesOfASessionComeFromItsNode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	since := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	asked := b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{
		Since: since, Unlisted: 2, Added: 12, Removed: 3, Nested: []string{"vendored"}, LeftOut: 3619,
		Files: []nodelink.AgentChangedFile{
			{Kind: "create", Path: "private/new.go", Added: 10, Version: "1.2"},
			{Kind: "renamed", Path: "logo.png", Hidden: "binary", Version: "1.3"},
			{Kind: "change", Path: strings.Repeat("x", changedPathMax+1)},
		},
	}, nil)
	response := b.phone.Get("/agent-sessions/" + id + "/changes")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != "no-store" {
		t.Fatalf("the answer may be kept: %q", kept)
	}
	found := coretest.Decode[AgentFolderChanges](t, response.Body.Bytes())
	wanted := []AgentChangedFile{
		{Kind: "create", Path: "private/new.go", Added: 10, Version: "1.2"},
		{Kind: "change", Path: "logo.png", Hidden: "binary", Version: "1.3"},
	}
	if !slices.Equal(found.Files, wanted) || found.Unlisted != 3 || found.LeftOut != 3619 || found.Added != 12 || !found.Since.Equal(since) || !slices.Equal(found.Nested, []string{"vendored"}) {
		t.Fatalf("the phone received %+v", found)
	}
	if !slices.Equal(*asked, []any{nodelink.AgentChangesAsk{SessionID: id}}) {
		t.Fatalf("the node was asked %+v", *asked)
	}

	files := b.answerWith(nodelink.MethodAgentDiff, nodelink.AgentChange{Kind: "move", Path: "other", Added: 1, Diff: "@@ -1 +1,2 @@\n a\n+secret words"}, nil)
	query := url.Values{"path": {"new name.go"}, "from": {"old&name.go"}}
	response = b.phone.Get("/agent-sessions/" + id + "/changes/file?" + query.Encode())
	coretest.WantStatus(t, response.Code, http.StatusOK)
	change := coretest.Decode[AgentChange](t, response.Body.Bytes())
	if change.Path != "new name.go" || change.From != "old&name.go" || change.Diff != "@@ -1 +1,2 @@\n a\n+secret words" || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("the phone received %+v", change)
	}
	if !slices.Equal(*files, []any{nodelink.AgentDiff{SessionID: id, Path: "new name.go", From: "old&name.go"}}) {
		t.Fatalf("the node was asked %+v", *files)
	}
	for _, text := range []string{"private/new.go", "secret words", "vendored"} {
		if b.tableCount(text) != 0 {
			t.Errorf("the hub stores %q", text)
		}
	}
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+id+"/changes/file").Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+uuid.NewString()+"/changes").Code, http.StatusNotFound)
}

func TestChangesThatCannotBeReadSayWhy(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		failure error
		status  int
		kind    string
	}{
		"an older node":      {nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), http.StatusConflict, "urn:tsynapse:" + olderNode},
		"a computer away":    {nodelink.ErrDisconnected, http.StatusServiceUnavailable, ""},
		"another folder":     {nodelink.Errorf(nodelink.CodeForbidden, "outside"), http.StatusForbidden, ""},
		"nothing to compare": {nodelink.Errorf(nodelink.CodeNotFound, "not known"), http.StatusNotFound, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.startOne().ID
			b.answerWith(nodelink.MethodAgentChanges, nil, test.failure)
			b.answerWith(nodelink.MethodAgentDiff, nil, test.failure)
			for _, path := range []string{"/changes", "/changes/file?path=a.txt"} {
				response := b.phone.Get("/agent-sessions/" + id + path)
				coretest.WantStatus(t, response.Code, test.status)
				if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != test.kind {
					t.Errorf("%s is a problem of the type %q", path, problem.Type)
				}
			}
		})
	}
	b := newBench(t)
	id := b.startOne().ID
	b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{Obstacle: "something new"}, nil)
	response := b.phone.Get("/agent-sessions/" + id + "/changes")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if found := coretest.Decode[AgentFolderChanges](t, response.Body.Bytes()); found.Obstacle != nodelink.ObstacleUnreadable || found.Files == nil || found.Nested == nil {
		t.Fatalf("an unknown obstacle is told as %+v", found)
	}
}

func TestANodeForgetsTheBeginningOfADeletedSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerWith(nodelink.MethodAgentGone, nil, nil)
	kept, removed := b.startOne().ID, b.startOne().ID
	b.deliver(removed, state(1, 1, "stopped"))
	b.linked(workshop)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+removed).Code, http.StatusNoContent)
	never := uuid.NewString()
	var result nodelink.AgentSyncResult
	report := nodelink.AgentSync{Instance: instance, Running: []nodelink.AgentRun{{SessionID: kept, Run: 1}}, Tracked: []string{kept, removed, never, "nonsense"}}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Gone, []string{removed, never}) {
		t.Fatalf("the node is told that %v are gone", result.Gone)
	}
	if !slices.Equal(*asked, []any{nodelink.AgentGone{SessionID: removed}}) {
		t.Fatalf("the node was told %+v", *asked)
	}
	if err := b.link(t.Context(), attic, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance, Tracked: []string{kept}}, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Gone, []string{kept}) {
		t.Fatalf("another node is told that %v are gone", result.Gone)
	}
}
