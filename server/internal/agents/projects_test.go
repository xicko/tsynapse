package agents

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestOneRepositoryOnTwoComputersIsOneProject(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{
		workshop: {"/work/app": repository("/work/app", sharedAddress), "/work/app/.worktrees/next": repository("/work/app", sharedAddress)},
		attic:    {`C:\code\App`: repository(`C:\code\App`, "Example.com/Team/App")},
	})
	first := b.startAt(workshop, "/work/app")
	b.startAt(workshop, "/work/app/.worktrees/next")
	third := b.startAt(attic, `C:\code\App`)
	b.wantProjects(`repository "app" on n7:/work/app n8:C:\code\App`)
	project := b.onlyProject()
	b.wantManager(project.ID, first.ID)
	if project.Repository != sharedAddress || project.Others != (AgentCount{Total: 2, AtWork: 2}) || project.Workers != (AgentCount{}) {
		t.Fatalf("the project is %+v", project)
	}
	if other := b.session(third.ID); other.ProjectID != project.ID || other.Role != "" {
		t.Fatalf("the session on the other computer is %q in %s", other.Role, other.ProjectID)
	}
	unknown := uuid.New()
	projectIDs, err := b.service.ProjectsOf(t.Context(), []uuid.UUID{uuid.MustParse(first.ID), uuid.MustParse(third.ID), unknown})
	if id := uuid.MustParse(project.ID); err != nil || !maps.Equal(projectIDs, map[uuid.UUID]uuid.UUID{uuid.MustParse(first.ID): id, uuid.MustParse(third.ID): id}) {
		t.Fatalf("the projects of the sessions are %v, %v", projectIDs, err)
	}
	b.ends(third.ID)
	computers := b.onlyProject().Computers
	if computers[0].NodeID != workshop || computers[0].AtWork != 2 || computers[1].Agents != 1 || computers[1].AtWork != 0 {
		t.Fatalf("the computers are %+v", computers)
	}
}

func TestAFolderWithoutARepositoryIsAProjectOnItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	notes := nodelink.AgentPlace{Kind: nodelink.PlaceFolder, Main: "/work/notes"}
	b.disks(map[string]disk{workshop: {"/work/notes": notes}, attic: {"/work/notes": notes}})
	b.startAt(workshop, "/work/notes")
	b.startAt(workshop, "/work/notes")
	b.startAt(attic, "/work/notes")
	b.wantProjects(`folder "notes" on n7:/work/notes`, `folder "notes" on n8:/work/notes`)
}

func TestSessionsFromBeforeTheUpdateLandInTheirProjects(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	old := b.startAt(workshop, "/work/app/.worktrees/old")
	b.clock.advance(time.Hour)
	pinned := b.startAt(attic, "/home/app")
	b.organized(pinned.ID, map[string]any{"pinned": true}, http.StatusOK)
	b.clock.advance(time.Hour)
	b.startAt(workshop, "/work/app")
	general := b.startAt(workshop, "/work")
	b.forgetsProjects()
	b.places()
	b.wantProjects(`folder "app" on n7:/work/app`, `folder "app" on n8:/home/app`, `folder "work" on n7:/work`)
	b.disks(map[string]disk{
		workshop: {
			"/work/app":                repository("/work/app", sharedAddress),
			"/work/app/.worktrees/old": {Kind: nodelink.PlaceGone},
			"/work":                    {Kind: nodelink.PlaceSeveral},
		},
		attic: {"/home/app": repository("/home/app", sharedAddress)},
	})
	b.places()
	b.wantProjects(`repository "app" on n7:/work/app n8:/home/app`, `session "claude in work" on n7:/work`)
	project := b.session(old.ID).ProjectID
	b.wantManager(project, pinned.ID)
	b.wantManager(b.session(general.ID).ProjectID, general.ID)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentPlaces] = func(string, any) (any, error) {
		t.Error("a folder was asked for again within a day")
		return nil, nil
	}
	b.places()
}

func TestAnOlderComputerIsJoinedAfterItsUpdate(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{workshop: {"/work/app": repository("/work/app", sharedAddress)}})
	b.startAt(workshop, "/work/app")
	told := b.fixture.Nodes.Handlers[nodelink.MethodAgentPlaces]
	b.connected(workshop, attic)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentPlaces] = func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.places is not supported here")
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentFolders] = func(string, any) (any, error) {
		return nodelink.AgentFolders{Folders: []nodelink.AgentFolder{{Path: "/old/app"}, {Path: "/old/other"}}}, nil
	}
	b.startAt(attic, "/old/app/server")
	b.startAt(attic, "/old/app/.worktrees/next")
	b.startAt(attic, "/old")
	b.startAt(attic, "/old/scratch")
	b.wantProjects(`folder "app" on n8:/old/app`, `folder "scratch" on n8:/old/scratch`, `repository "app" on n7:/work/app`, `session "claude in old" on n8:/old`)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentPlaces] = told
	b.disks(map[string]disk{
		workshop: {"/work/app": repository("/work/app", sharedAddress)},
		attic:    {"/old/app/server": repository("/old/app", sharedAddress), "/old/app/.worktrees/next": repository("/old/app", sharedAddress), "/old": {Kind: nodelink.PlaceSeveral}},
	})
	b.places()
	b.wantProjects(`folder "scratch" on n8:/old/scratch`, `repository "app" on n7:/work/app n8:/old/app`, `session "claude in old" on n8:/old`)
}

func TestARepositoryThatGetsAnAddressIsJoined(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	disks := map[string]disk{workshop: {"/work/app": repository("/work/app", "")}, attic: {"/home/app": repository("/home/app", sharedAddress)}}
	b.disks(disks)
	first := b.startAt(workshop, "/work/app")
	project := b.session(first.ID).ProjectID
	coretest.WantStatus(t, b.phone.Patch("/agent-projects/"+project, map[string]any{"name": "Our app"}).Code, http.StatusOK)
	b.startAt(attic, "/home/app")
	b.wantProjects(`repository "Our app" on n7:/work/app`, `repository "app" on n8:/home/app`)
	disks[workshop]["/work/app"] = repository("/work/app", sharedAddress)
	b.clock.advance(placesKeptFor + time.Minute)
	b.places()
	b.wantProjects(`repository "Our app" on n7:/work/app n8:/home/app`)
}

func TestTheOwnerMovesASessionOfAGeneralFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{workshop: {"/work": {Kind: nodelink.PlaceSeveral}, "/work/app": repository("/work/app", sharedAddress)}})
	first, general, other := b.startAt(workshop, "/work/app"), b.startAt(workshop, "/work"), b.startAt(workshop, "/work")
	b.wantProjects(`repository "app" on n7:/work/app`, `session "claude in work" on n7:/work`, `session "claude in work" on n7:/work`)
	app, alone := b.session(first.ID).ProjectID, b.session(other.ID).ProjectID
	b.organized(first.ID, map[string]any{"projectId": alone}, http.StatusUnprocessableEntity)
	b.organized(first.ID, map[string]any{"projectId": first.ID}, http.StatusNotFound)
	b.organized(general.ID, map[string]any{"projectId": app, "role": "manager"}, http.StatusOK)
	b.wantProjects(`repository "app" on n7:/work+/work/app`, `session "claude in work" on n7:/work`)
	b.wantManager(app, general.ID)
	b.places()
	b.startAt(workshop, "/work/app")
	b.wantManager(app, general.ID)
	if !b.session(general.ID).Moved || b.session(first.ID).Moved {
		t.Fatal("the sessions do not say which one was moved")
	}
	b.organized(general.ID, map[string]any{"role": "none"}, http.StatusUnprocessableEntity)
	b.organized(general.ID, map[string]any{"projectId": ""}, http.StatusOK)
	b.wantManager(b.session(general.ID).ProjectID, general.ID)
	if back := b.session(general.ID).ProjectID; back == app || back == alone {
		t.Fatalf("the session belongs to %s", back)
	}
	if manager := b.project(app).Manager; manager == nil || manager.ID == general.ID {
		t.Fatalf("the manager is %+v", manager)
	}
}

func TestANewSessionReplacesOnlyAManagerThatEnded(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second := b.startOne(), b.startOne()
	project := b.session(first.ID).ProjectID
	b.wantManager(project, first.ID)
	b.ends(first.ID)
	b.wantManager(project, first.ID)
	third := b.startOne()
	b.wantManager(project, third.ID)
	fourth := b.startAt(workshop, "/work/app", map[string]any{"asManager": true})
	b.wantManager(project, fourth.ID)
	b.ends(fourth.ID)
	b.organized(fourth.ID, map[string]any{"archived": true, "role": "manager"}, http.StatusUnprocessableEntity)
	b.organized(fourth.ID, map[string]any{"archived": true}, http.StatusOK)
	b.wantManager(project, third.ID)
	b.organized(fourth.ID, map[string]any{"role": "manager"}, http.StatusOK)
	b.wantManager(project, fourth.ID)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+fourth.ID).Code, http.StatusNoContent)
	b.wantManager(project, third.ID)
	response := b.phone.Patch("/agent-projects/"+project, map[string]any{"managerId": second.ID})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	b.wantManager(project, second.ID)
}

func TestAWorkerNeedsAManager(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.startOne()
	b.organized(first.ID, map[string]any{"role": "worker"}, http.StatusConflict)
	project := b.onlyProject()
	b.wantManager(project.ID, first.ID)
	second := b.startOne()
	b.organized(second.ID, map[string]any{"role": "worker"}, http.StatusOK)
	if project := b.onlyProject(); project.Workers != (AgentCount{Total: 1, AtWork: 1}) || project.Others != (AgentCount{}) || b.session(second.ID).Role != roleWorker {
		t.Fatalf("the project is %+v", project)
	}
	b.ends(first.ID)
	b.organized(first.ID, map[string]any{"archived": true}, http.StatusOK)
	if project := b.project(project.ID); project.Manager != nil || project.Workers.Total != 1 {
		t.Fatalf("the worker leads the project: %+v", project)
	}
	b.organized(second.ID, map[string]any{"role": "none"}, http.StatusOK)
	b.wantManager(project.ID, second.ID)
}

func TestProjectsAreRenamedHiddenAndJoined(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second := b.startAt(workshop, "/work/app"), b.startAt(workshop, "/work/site")
	app, site := b.session(first.ID).ProjectID, b.session(second.ID).ProjectID
	coretest.WantStatus(t, b.phone.Patch("/agent-projects/"+site, map[string]any{"name": "Web\nsite", "hidden": true}).Code, http.StatusOK)
	b.wantProjects(`folder "app" on n7:/work/app`)
	if hidden := b.projects("hidden=true"); len(hidden) != 1 || hidden[0].Name != "Web site" || !hidden[0].Hidden {
		t.Fatalf("the hidden projects are %+v", hidden)
	}
	b.startAt(workshop, "/work/site")
	b.wantProjects(`folder "Web site" on n7:/work/site`, `folder "app" on n7:/work/app`)
	coretest.WantStatus(t, b.phone.Patch("/agent-projects/"+site, map[string]any{"name": ""}).Code, http.StatusOK)
	coretest.WantStatus(t, b.phone.Post("/agent-projects/"+site+"/merge", map[string]any{"into": site}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Post("/agent-projects/"+site+"/merge", map[string]any{"into": first.ID}).Code, http.StatusNotFound)
	response := b.phone.Post("/agent-projects/"+site+"/merge", map[string]any{"into": app})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if joined := coretest.Decode[AgentProject](t, response.Body.Bytes()); joined.ID != app || joined.Manager.ID != first.ID || joined.Others.Total != 2 {
		t.Fatalf("the joined project is %+v", joined)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-projects/"+site).Code, http.StatusNotFound)
	b.startAt(workshop, "/work/site")
	b.wantProjects(`folder "app" on n7:/work/app+/work/site`)
	published := b.fixture.Events.Published()
	if !slices.Contains(published, events.AgentProjectUpdated) {
		t.Fatalf("the events are %v", published)
	}
	merged := coretest.AuditEntry{Action: mergeProjectAction, Target: site, Outcome: core.Succeeded}
	if !slices.Contains(b.fixture.Audit.Entries(), merged) {
		t.Fatalf("the join is not in the activity: %+v", b.fixture.Audit.Entries())
	}
}

func TestAProjectSaysWhatWaitsAndWhatItsManagerSaid(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second, elsewhere := b.startOne(), b.startOne(), b.startAt(workshop, "/work/site")
	b.deliver(first.ID, state(1, 1, stateWorking), said(2, "the parser is done"), said(3, "the tests\nare next"))
	b.organized(second.ID, map[string]any{"role": "worker"}, http.StatusOK)
	b.deliver(second.ID, state(1, 1, stateWorking), said(2, "I look around"))
	b.ask(second.ID)
	project := b.project(b.session(first.ID).ProjectID)
	if project.Saying != "the tests are next" || project.Waiting != 1 {
		t.Fatalf("the project says %q and %d wait", project.Saying, project.Waiting)
	}
	response := b.phone.Get("/agent-approvals?status=pending&projectId=" + project.ID)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	asked := coretest.Decode[core.Page[AgentApproval]](t, response.Body.Bytes()).Items
	if len(asked) != 1 || asked[0].ProjectID != project.ID || asked[0].Role != roleWorker {
		t.Fatalf("the requests of the project are %+v", asked)
	}
	other := b.phone.Get("/agent-approvals?projectId=" + b.session(elsewhere.ID).ProjectID)
	if asked := coretest.Decode[core.Page[AgentApproval]](t, other.Body.Bytes()).Items; len(asked) != 0 {
		t.Fatalf("the requests of the other project are %+v", asked)
	}
	b.organized(second.ID, map[string]any{"role": "none"}, http.StatusOK)
	coretest.WantStatus(t, b.phone.Put("/agent-sessions/"+second.ID+"/seen", map[string]any{"sequence": 1}).Code, http.StatusNoContent)
	b.ends(second.ID)
	if others := b.project(project.ID).Others; others != (AgentCount{Total: 1, Unseen: 1}) {
		t.Fatalf("the other conversations are %+v", others)
	}
	list := b.phone.Get("/agent-sessions?projectId=" + project.ID)
	if sessions := coretest.Decode[core.Page[AgentSession]](t, list.Body.Bytes()).Items; len(sessions) != 2 {
		t.Fatalf("the sessions of the project are %+v", sessions)
	}
}

func TestPinnedProjectsComeFirstAndPagesDoNotRepeat(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var pinned string
	for _, folder := range []string{"/work/a", "/work/b", "/work/c", "/work/d", "/work/e"} {
		session := b.startAt(workshop, folder)
		b.clock.advance(time.Minute)
		if folder == "/work/b" {
			pinned = session.ID
		}
	}
	project := "/agent-projects/" + b.session(pinned).ProjectID
	coretest.WantStatus(t, b.phone.Patch(project, map[string]any{"pinned": true}).Code, http.StatusOK)
	b.startAt(workshop, "/work/b", map[string]any{"asManager": true})
	b.clock.advance(-time.Minute)
	var names []string
	for cursor := ""; ; {
		response := b.phone.Get("/agent-projects?limit=2&cursor=" + cursor)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		page := coretest.Decode[core.Page[AgentProject]](t, response.Body.Bytes())
		for _, project := range page.Items {
			names = append(names, project.Name)
		}
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}
	if want := []string{"b", "e", "d", "c", "a"}; !slices.Equal(names, want) {
		t.Fatalf("the projects are %q, want %q", names, want)
	}
	if !b.projects()[0].Pinned || !b.session(pinned).Pinned {
		t.Fatal("the project does not say that it is pinned")
	}
	coretest.WantStatus(t, b.phone.Patch(project, map[string]any{"pinned": false}).Code, http.StatusOK)
	if b.projects()[0].Pinned || b.session(pinned).Pinned {
		t.Fatal("the project is still pinned")
	}
}

func TestTheManagerIsWhoeverWorksOnTheTask(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second := b.handedOver()
	project := b.session(first).ProjectID
	b.wantManager(project, second)
	b.deliver(second, state(1, 1, stateWorking), state(2, 1, stateIdle))
	b.wantManager(project, second)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+first+"/messages", map[string]any{"text": "go on yourself"}).Code, http.StatusAccepted)
	b.deliver(first, state(6, 2, stateWorking))
	b.wantState(first, stateWorking)
	b.places()
	b.wantManager(project, first)
}

func TestSessionsStartMoveAndGoAtOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	done := make(chan struct{})
	for worker := range 4 {
		go func() {
			defer func() { done <- struct{}{} }()
			for range 6 {
				directory := []string{"/work/app", "/work/site"}[worker%2]
				chosen := target(workshop)
				chosen["directory"] = directory
				response := b.laptop.Post("/agent-sessions", map[string]any{"prompt": "go on", "targets": []map[string]any{chosen, chosen}})
				sessions := coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items
				if response.Code != http.StatusCreated || len(sessions) != 2 {
					t.Errorf("the start answered %d", response.Code)
					return
				}
				b.phone.Post("/agent-sessions/" + sessions[0].ID + "/stop")
				b.phone.Patch("/agent-sessions/"+sessions[1].ID, map[string]any{"role": "manager"})
				if code := b.phone.Delete("/agent-sessions/" + sessions[0].ID).Code; code != http.StatusNoContent {
					t.Errorf("the removal answered %d", code)
				}
			}
		}()
	}
	for range 4 {
		until.Received(t, done)
	}
	for _, project := range b.projects() {
		if project.Manager == nil || project.Others.Total != 11 {
			t.Fatalf("the project is %+v", project)
		}
	}
}
