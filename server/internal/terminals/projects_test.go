package terminals

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAComputerTellsWhatItsProjectsName(t *testing.T) {
	t.Parallel()
	r := &rig{t: t}
	r.build(map[string]nodelink.Handler{
		nodelink.MethodTerminalProjects: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			return nodelink.TerminalProjects{Complete: true, Projects: []nodelink.TerminalProject{
				{Folder: "/projects/shop", Tasks: []nodelink.ProjectTask{{Name: "test", Line: "npm run test", Does: "vitest"}}},
			}}, nil
		},
	})
	path := "/terminal-projects?nodeId=" + nodeID
	var list TerminalProjectList
	if err := json.Unmarshal(r.request(me, http.MethodGet, path, nil, http.StatusOK), &list); err != nil {
		t.Fatal(err)
	}
	want := TerminalProjectList{Complete: true, Items: []TerminalProject{
		{Folder: "/projects/shop", Tasks: []ProjectTask{{Name: "test", Line: "npm run test", Does: "vitest"}}},
	}}
	if !reflect.DeepEqual(list, want) {
		t.Fatalf("the projects are %+v", list)
	}
	r.request(nobody, http.MethodGet, path, nil, http.StatusForbidden)
	r.request(me, http.MethodGet, "/terminal-projects?nodeId=other", nil, http.StatusServiceUnavailable)
}

func TestAnOlderComputerNamesNoProject(t *testing.T) {
	t.Parallel()
	r := &rig{t: t}
	r.build(map[string]nodelink.Handler{})
	var list TerminalProjectList
	if err := json.Unmarshal(r.request(me, http.MethodGet, "/terminal-projects?nodeId="+nodeID, nil, http.StatusOK), &list); err != nil {
		t.Fatal(err)
	}
	if list.Complete || list.Items == nil || len(list.Items) != 0 {
		t.Fatalf("the projects are %+v", list)
	}
}
