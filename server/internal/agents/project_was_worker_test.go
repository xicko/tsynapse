package agents

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) hiredInto(projectID, directory string) AgentSession {
	b.t.Helper()
	session := b.startAt(workshop, directory)
	b.organized(session.ID, map[string]any{"projectId": projectID, "role": "worker"}, http.StatusOK)
	return b.session(session.ID)
}

func (b *bench) fromLaptop(id string, wanted map[string]any, status int) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.laptop.Patch("/agent-sessions/"+id, wanted).Code, status)
}

func (b *bench) wantNoManager(id string) {
	b.t.Helper()
	b.places()
	session := b.session(id)
	if project := b.project(session.ProjectID); project.Manager != nil || session.Role != "" {
		b.t.Fatalf("%s is %q in a project led by %+v", id, session.Role, project.Manager)
	}
}

func TestAWorkerThatAComputerGivesBackDoesNotLead(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	garden := b.session(b.startAt(workshop, "/work/garden").ID).ProjectID
	worker := b.hiredInto(garden, "/work/app")
	b.onlyPhoneAllows()

	b.fromLaptop(worker.ID, map[string]any{"projectId": ""}, http.StatusOK)
	b.wantNoManager(worker.ID)
	b.fromLaptop(worker.ID, map[string]any{"projectId": garden}, http.StatusOK)
	b.fromLaptop(worker.ID, map[string]any{"projectId": "", "role": "none"}, http.StatusOK)
	b.wantNoManager(worker.ID)
	b.fromLaptop(worker.ID, map[string]any{"role": "manager"}, http.StatusForbidden)
	b.wantAsked(managerConsent, "start other agents")
	b.fromLaptop(worker.ID, map[string]any{"newProject": "Mine"}, http.StatusForbidden)
	b.wantNoManager(worker.ID)

	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+worker.ID, map[string]any{"role": "manager"}).Code, http.StatusOK)
	b.wantManager(b.session(worker.ID).ProjectID, worker.ID)
	b.fromLaptop(worker.ID, map[string]any{"projectId": garden}, http.StatusOK)
	b.fromLaptop(worker.ID, map[string]any{"projectId": ""}, http.StatusOK)
	b.wantManager(b.session(worker.ID).ProjectID, worker.ID)
}

func TestAWorkerDoesNotFollowAManagerThatAComputerArchives(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	manager := b.startAt(workshop, "/work/garden")
	garden := b.session(manager.ID).ProjectID
	worker := b.hiredInto(garden, "/work/garden")
	b.onlyPhoneAllows()
	b.ends(manager.ID)
	b.fromLaptop(worker.ID, map[string]any{"role": "none"}, http.StatusOK)
	b.fromLaptop(manager.ID, map[string]any{"archived": true}, http.StatusOK)
	b.wantNoManager(worker.ID)
}

func TestAWorkerFromAGeneralFolderLeadsNoNewProjectWithoutThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{workshop: {"/work": {Kind: nodelink.PlaceSeveral}}})
	garden := b.session(b.startAt(workshop, "/work/garden").ID).ProjectID
	worker := b.hiredInto(garden, "/work")
	b.onlyPhoneAllows()
	b.fromLaptop(worker.ID, map[string]any{"projectId": ""}, http.StatusOK)
	b.wantManager(b.session(worker.ID).ProjectID, worker.ID)
	b.fromLaptop(worker.ID, map[string]any{"newProject": "Mine"}, http.StatusForbidden)
	b.wantAsked(managerConsent, "start other agents")
}

func TestAWorkerThatThePhoneGivesBackLeads(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	garden := b.session(b.startAt(workshop, "/work/garden").ID).ProjectID
	worker := b.hiredInto(garden, "/work/app")
	b.onlyPhoneAllows()
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+worker.ID, map[string]any{"projectId": ""}).Code, http.StatusOK)
	b.wantManager(b.session(worker.ID).ProjectID, worker.ID)
}

func TestTheNextAgentAfterAWorkerThatWasGivenBackDoesNotLeadEither(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	garden := b.session(b.startAt(workshop, "/work/garden").ID).ProjectID
	b.handsOver("claude", nil)
	first := b.atLimit()
	b.organized(first, map[string]any{"projectId": garden, "role": "worker"}, http.StatusOK)
	b.onlyPhoneAllows()
	b.fromLaptop(first, map[string]any{"projectId": ""}, http.StatusOK)
	b.handOver()
	told := b.session(first).HandOver
	if told == nil || told.ToID == "" {
		t.Fatalf("nobody took over: %+v", told)
	}
	b.wantNoManager(first)
	b.wantNoManager(told.ToID)
}
