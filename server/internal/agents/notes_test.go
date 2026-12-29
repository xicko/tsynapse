package agents

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	placeOfNotes = "nodeId=" + workshop + "&directory=%2Fwork%2Fapp"
	oneNote      = "/agent-notes/use-pnpm.md?" + placeOfNotes
)

func TestTheNotesOfClaudeCode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentNotes] = func(_ string, parameters any) (any, error) {
		if parameters != (nodelink.AgentNotesWanted{Directory: "/work/app"}) {
			t.Errorf("the node was asked for %+v", parameters)
		}
		return nodelink.AgentNotes{Complete: true, Notes: []nodelink.AgentNote{{Name: "use-pnpm.md", Title: "Use\npnpm", About: "never npm"}, {Title: "without a name"}}}, nil
	}
	response := b.phone.Get("/agent-notes?" + placeOfNotes)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := AgentNoteList{Complete: true, Items: []AgentNote{{Name: "use-pnpm.md", Title: "Use pnpm", About: "never npm"}}}
	if list := coretest.Decode[AgentNoteList](t, response.Body.Bytes()); !reflect.DeepEqual(list, want) {
		t.Fatalf("the phone received %+v", list)
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentNote] = func(_ string, parameters any) (any, error) {
		if parameters != (nodelink.AgentNoteWanted{Directory: "/work/app", Name: "use-pnpm.md"}) {
			t.Errorf("the node was asked for %+v", parameters)
		}
		return nodelink.AgentNoteRead{Text: "Always pnpm.", Version: "one"}, nil
	}
	response = b.phone.Get(oneNote)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if read := coretest.Decode[AgentNoteText](t, response.Body.Bytes()); read != (AgentNoteText{Text: "Always pnpm.", Version: "one"}) {
		t.Fatalf("the phone received %+v", read)
	}
}

func TestANoteIsDeletedOnlyAsItWasRead(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	isDeleted, failure := true, error(nil)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentDeleteNote] = func(_ string, parameters any) (any, error) {
		if parameters != (nodelink.AgentNoteDelete{Directory: "/work/app", Name: "use-pnpm.md", Version: "one"}) {
			t.Errorf("the node was asked for %+v", parameters)
		}
		return nodelink.AgentNoteDeleted{Deleted: isDeleted}, failure
	}
	coretest.WantStatus(t, b.phone.Delete(oneNote).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Delete(oneNote+"&version=one").Code, http.StatusNoContent)
	isDeleted = false
	coretest.WantStatus(t, b.phone.Delete(oneNote+"&version=one").Code, http.StatusPreconditionFailed)
	failure = nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	coretest.WantStatus(t, b.phone.Delete(oneNote+"&version=one").Code, http.StatusConflict)

	nobody := coretest.Serve(t, b.service, identity.Caller{DeviceID: "tagged"})
	coretest.WantStatus(t, nobody.Get("/agent-notes?"+placeOfNotes).Code, http.StatusForbidden)
	coretest.WantStatus(t, nobody.Get(oneNote).Code, http.StatusForbidden)
	coretest.WantStatus(t, nobody.Delete(oneNote+"&version=one").Code, http.StatusForbidden)
}
