package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) wantNewFolders(want ...string) {
	b.t.Helper()
	response := b.laptop.Get("/agent-new-folders")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	var have []string
	for _, folder := range coretest.Decode[NewAgentFolderList](b.t, response.Body.Bytes()).Items {
		have = append(have, folder.NodeID+":"+folder.Directory)
	}
	if !slices.Equal(have, want) {
		b.t.Fatalf("the folders of new projects are %q, want %q", have, want)
	}
}

func TestTheFolderOfANewProjectIsNamedUntilAnAgentWorkedThere(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesFolders()
	b.disks(map[string]disk{workshop: {"/work/garden": repository("/work/garden", ""), "/work/shed": repository("/work/shed", "")}})
	b.wantNewFolders()
	b.makesProject("/work/garden", map[string]any{"new": true, "repository": true}, http.StatusCreated)
	b.clock.advance(time.Minute)
	b.makesProject("/work/shed", map[string]any{"new": true, "repository": true, "name": "Shed"}, http.StatusCreated)
	b.wantNewFolders("n7:/work/shed", "n7:/work/garden")

	b.node.startErr = func(string) error { return nodelink.Errorf(nodelink.CodeInvalid, "no such model") }
	b.startAt(workshop, "/work/shed")
	b.places()
	b.wantNewFolders("n7:/work/shed", "n7:/work/garden")

	b.node.startErr = nil
	session := b.startAt(workshop, "/work/shed")
	b.wantNewFolders("n7:/work/garden")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+session.ID+"/stop").Code, http.StatusAccepted)
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+session.ID, map[string]any{"archived": true}).Code, http.StatusOK)
	b.wantNewFolders("n7:/work/garden")
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+session.ID).Code, http.StatusNoContent)
	b.wantNewFolders("n7:/work/garden")
}

func TestAFolderThatIsGoneIsNoLongerNamed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesFolders()
	b.makesProject("/work/garden", map[string]any{"new": true}, http.StatusCreated)
	b.disks(map[string]disk{workshop: {"/work/garden": {Kind: nodelink.PlaceFolder, Main: "/work/garden"}}})
	b.places()
	b.wantNewFolders("n7:/work/garden")
	b.disks(map[string]disk{workshop: {"/work/garden": {Kind: nodelink.PlaceGone}}})
	b.places()
	b.wantNewFolders()
}
