package agents

import (
	"maps"
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) makesFolders() *[]nodelink.AgentNewFolder {
	var made []nodelink.AgentNewFolder
	b.fixture.Nodes.Handlers[nodelink.MethodAgentMakeFolder] = func(_ string, asked any) (any, error) {
		wanted, _ := asked.(nodelink.AgentNewFolder)
		made = append(made, wanted)
		return nodelink.AgentFolderMade{Folder: wanted.Folder}, nil
	}
	return &made
}

func (b *bench) makesProject(directory string, also map[string]any, status int) AgentProjectMade {
	b.t.Helper()
	wanted := map[string]any{"name": "Garden plans", "nodeId": workshop, "directory": directory}
	maps.Copy(wanted, also)
	response := b.phone.Post("/agent-projects", wanted)
	coretest.WantStatus(b.t, response.Code, status)
	if status != http.StatusCreated {
		return AgentProjectMade{}
	}
	return coretest.Decode[AgentProjectMade](b.t, response.Body.Bytes())
}

func TestALoneSessionGetsANewProject(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{workshop: {"/work": {Kind: nodelink.PlaceSeveral}, "/work/app": repository("/work/app", sharedAddress)}})
	lone, other := b.startAt(workshop, "/work"), b.startAt(workshop, "/work")
	alone := b.session(lone.ID).ProjectID
	b.organized(lone.ID, map[string]any{"newProject": " Garden\nplans "}, http.StatusOK)
	made := b.session(lone.ID).ProjectID
	if made == alone || b.session(other.ID).ProjectID == made {
		t.Fatalf("the session is in %s, the other one in %s", made, b.session(other.ID).ProjectID)
	}
	b.wantManager(made, lone.ID)
	b.wantProjects(`folder "Garden plans" on n7:/work`, `session "claude in work" on n7:/work`)

	b.organized(other.ID, map[string]any{"projectId": made}, http.StatusOK)
	b.wantManager(made, lone.ID)
	coretest.WantStatus(t, b.phone.Patch("/agent-projects/"+made, map[string]any{"name": "Vegetables", "hidden": true}).Code, http.StatusOK)
	if hidden := b.projects("hidden=true"); len(hidden) != 1 || hidden[0].Name != "Vegetables" {
		t.Fatalf("the hidden projects are %s", summaryOf(hidden))
	}
	coretest.WantStatus(t, b.phone.Patch("/agent-projects/"+made, map[string]any{"name": "", "hidden": false}).Code, http.StatusOK)
	if name := b.project(made).Name; name != "Garden plans" {
		t.Fatalf("without the name of the owner it is called %q", name)
	}

	app := b.startAt(workshop, "/work/app")
	coretest.WantStatus(t, b.phone.Post("/agent-projects/"+made+"/merge", map[string]any{"into": b.session(app.ID).ProjectID}).Code, http.StatusOK)
	b.clock.advance(2 * placesKeptFor)
	b.places()
	b.wantProjects(`repository "app" on n7:/work+/work/app`)
	for _, session := range []AgentSession{lone, other} {
		b.organized(session.ID, map[string]any{"projectId": ""}, http.StatusOK)
	}
	b.wantProjects(`repository "app" on n7:/work/app`, `session "claude in work" on n7:/work`, `session "claude in work" on n7:/work`)
}

func TestANewProjectGoesWhenItsSessionIsTakenBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{workshop: {"/work": {Kind: nodelink.PlaceSeveral}}})
	lone := b.startAt(workshop, "/work")
	b.organized(lone.ID, map[string]any{"newProject": "Garden"}, http.StatusOK)
	made := b.session(lone.ID).ProjectID
	b.organized(lone.ID, map[string]any{"projectId": ""}, http.StatusOK)
	coretest.WantStatus(t, b.phone.Get("/agent-projects/"+made).Code, http.StatusNotFound)
	b.wantProjects(`session "claude in work" on n7:/work`)
	b.organized(lone.ID, map[string]any{"newProject": "Garden", "projectId": made}, http.StatusUnprocessableEntity)
	b.organized(lone.ID, map[string]any{"newProject": " \n"}, http.StatusUnprocessableEntity)
}

func TestSessionsLandInTheProjectThatWasMadeInTheirFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	made := b.makesFolders()
	b.disks(map[string]disk{workshop: {"/work/garden": repository("/work/garden", "")}})
	project := b.makesProject("/work/garden", map[string]any{"new": true, "repository": true}, http.StatusCreated)
	if want := (nodelink.AgentNewFolder{Folder: "/work/garden", Repository: true}); len(*made) != 1 || (*made)[0] != want || project.Directory != "/work/garden" {
		t.Fatalf("made %+v, answered %+v", *made, project)
	}
	b.clock.advance(time.Hour)
	b.places()
	b.wantProjects("")
	session := b.startAt(workshop, "/work/garden")
	b.wantManager(project.Project.ID, session.ID)
	b.wantProjects(`repository "Garden plans" on n7:/work/garden`)
	b.disks(map[string]disk{workshop: {"/work/garden": repository("/work/garden", sharedAddress)}})
	b.clock.advance(2 * placesKeptFor)
	b.places()
	if later := b.project(project.Project.ID); later.Repository != sharedAddress || later.Name != "Garden plans" {
		t.Fatalf("with a remote it is %+v", later)
	}
	b.makesProject("/work/garden", map[string]any{"new": true}, http.StatusConflict)
	if len(*made) != 1 {
		t.Fatalf("a folder that belongs to a project was made: %+v", *made)
	}
}

func TestAProjectTakesAFolderThatIsThere(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.disks(map[string]disk{workshop: {"/work/notes": {Kind: nodelink.PlaceFolder, Main: "/work/notes"}, "/work": {Kind: nodelink.PlaceSeveral}, "/work/old": {Kind: nodelink.PlaceGone}}})
	project := b.makesProject("/work/notes", nil, http.StatusCreated)
	session := b.startAt(workshop, "/work/notes")
	b.wantManager(project.Project.ID, session.ID)
	b.disks(map[string]disk{workshop: {"/work/notes": {Kind: nodelink.PlaceSeveral}}})
	b.clock.advance(2 * placesKeptFor)
	b.places()
	b.wantProjects(`folder "Garden plans" on n7:/work/notes`)
	b.disks(map[string]disk{workshop: {"/work": {Kind: nodelink.PlaceSeveral}, "/work/old": {Kind: nodelink.PlaceGone}}})
	for _, folder := range []string{"/work", "/work/old", "/elsewhere"} {
		b.makesProject(folder, nil, http.StatusUnprocessableEntity)
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentMakeFolder] = func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.makeFolder is not supported here")
	}
	b.makesProject("/work/new", map[string]any{"new": true}, http.StatusConflict)
}

func TestAComputerNeedsThePhoneForAFolderElsewhereAndForAManager(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	made := b.makesFolders()
	first, second := b.startAt(workshop, "/work/app"), b.startAt(workshop, "/work/app")
	b.onlyPhoneAllows()
	wanted := map[string]any{"name": "Garden", "nodeId": attic, "directory": "/work/garden", "new": true}
	coretest.WantStatus(t, b.laptop.Post("/agent-projects", wanted).Code, http.StatusForbidden)
	b.wantAsked(newFolderConsent, "/work/garden")
	if len(*made) != 0 {
		t.Fatal("the folder was made without the phone")
	}
	coretest.WantStatus(t, b.laptop.Patch("/agent-sessions/"+second.ID, map[string]any{"newProject": "Mine"}).Code, http.StatusForbidden)
	b.wantAsked(managerConsent, "start other agents")
	coretest.WantStatus(t, b.laptop.Patch("/agent-sessions/"+first.ID, map[string]any{"newProject": "Mine"}).Code, http.StatusOK)
	b.wantManager(b.session(first.ID).ProjectID, first.ID)
	if b.session(first.ID).ProjectID == b.session(second.ID).ProjectID {
		t.Fatal("the manager is still in its old project")
	}
}
