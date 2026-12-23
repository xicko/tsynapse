package terminals

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestATypedFolderIsCompletedByItsComputer(t *testing.T) {
	t.Parallel()
	r := &rig{t: t}
	r.build(map[string]nodelink.Handler{
		nodelink.MethodTerminalFolders: func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var asked nodelink.TerminalFolders
			if err := json.Unmarshal(body, &asked); err != nil {
				return nil, err
			}
			return nodelink.TerminalFolderList{Folders: []string{asked.Prefix + "jects"}, Complete: true}, nil
		},
	})
	path := "/terminal-folders?nodeId=" + nodeID + "&prefix=~/pro"
	var list TerminalFolderList
	if err := json.Unmarshal(r.request(me, http.MethodGet, path, nil, http.StatusOK), &list); err != nil {
		t.Fatal(err)
	}
	if !list.Complete || !slices.Equal(list.Items, []string{"~/projects"}) {
		t.Fatalf("the folders are %+v", list)
	}
	r.request(nobody, http.MethodGet, path, nil, http.StatusForbidden)
	r.request(me, http.MethodGet, "/terminal-folders?nodeId=other&prefix=~/pro", nil, http.StatusServiceUnavailable)
}

func TestAnOlderComputerCompletesNothing(t *testing.T) {
	t.Parallel()
	r := &rig{t: t}
	r.build(map[string]nodelink.Handler{})
	var list TerminalFolderList
	if err := json.Unmarshal(r.request(me, http.MethodGet, "/terminal-folders?nodeId="+nodeID, nil, http.StatusOK), &list); err != nil {
		t.Fatal(err)
	}
	if list.Complete || list.Items == nil || len(list.Items) != 0 {
		t.Fatalf("the folders are %+v", list)
	}
}
