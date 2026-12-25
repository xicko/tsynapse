package agents

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const sharedAddress = "example.com/team/app"

type disk map[string]nodelink.AgentPlace

func (b *bench) connected(nodeIDs ...string) {
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: nodeIDs}
}

func (b *bench) disks(disks map[string]disk) {
	b.t.Helper()
	var nodeIDs []string
	for nodeID := range disks {
		nodeIDs = append(nodeIDs, nodeID)
	}
	b.connected(nodeIDs...)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentPlaces] = func(nodeID string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentPlacesAsk)
		var answer nodelink.AgentPlaces
		for _, folder := range asked.Folders {
			if place, isKnown := disks[nodeID][folder]; isKnown {
				place.Folder = folder
				answer.Places = append(answer.Places, place)
			}
		}
		return answer, nil
	}
}

func repository(main, remote string) nodelink.AgentPlace {
	return nodelink.AgentPlace{Kind: nodelink.PlaceRepository, Main: main, Remote: remote}
}

func (b *bench) places() {
	b.t.Helper()
	if err := b.service.placeAll(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) startAt(nodeID, directory string, also ...map[string]any) AgentSession {
	b.t.Helper()
	chosen := target(nodeID)
	chosen["directory"] = directory
	wanted := map[string]any{"prompt": "go on", "targets": []map[string]any{chosen}}
	for _, extra := range also {
		for name, value := range extra {
			wanted[name] = value
		}
	}
	response := b.laptop.Post("/agent-sessions", wanted)
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items[0]
}

func (b *bench) projects(query ...string) []AgentProject {
	b.t.Helper()
	response := b.phone.Get("/agent-projects?" + strings.Join(query, "&"))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AgentProject]](b.t, response.Body.Bytes()).Items
}

func (b *bench) onlyProject() AgentProject {
	b.t.Helper()
	projects := b.projects()
	if len(projects) != 1 {
		b.t.Fatalf("there are %d projects, want one: %s", len(projects), summaryOf(projects))
	}
	return projects[0]
}

func (b *bench) project(id string) AgentProject {
	b.t.Helper()
	response := b.phone.Get("/agent-projects/" + id)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentProject](b.t, response.Body.Bytes())
}

func (b *bench) wantProjects(want ...string) {
	b.t.Helper()
	if have := strings.Split(summaryOf(b.projects()), "\n"); !slices.Equal(have, want) {
		b.t.Fatalf("the projects are\n%s\nwant\n%s", strings.Join(have, "\n"), strings.Join(want, "\n"))
	}
}

func summaryOf(projects []AgentProject) string {
	var lines []string
	for _, project := range projects {
		var places []string
		for _, computer := range project.Computers {
			places = append(places, computer.NodeID+":"+strings.Join(computer.Folders, "+"))
		}
		slices.Sort(places)
		lines = append(lines, fmt.Sprintf("%s %q on %s", project.Kind, project.Name, strings.Join(places, " ")))
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

func (b *bench) wantManager(projectID, sessionID string) {
	b.t.Helper()
	project := b.project(projectID)
	if project.Manager == nil || project.Manager.ID != sessionID || project.Manager.Role != roleManager {
		b.t.Fatalf("the manager is %+v, want %s", project.Manager, sessionID)
	}
	if session := b.session(sessionID); session.Role != roleManager || session.ProjectID != projectID {
		b.t.Fatalf("the manager says it is %q in %s", session.Role, session.ProjectID)
	}
}

func (b *bench) organized(id string, wanted map[string]any, status int) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Patch("/agent-sessions/"+id, wanted).Code, status)
}

func (b *bench) forgetsProjects() {
	b.t.Helper()
	for _, statement := range []string{
		"UPDATE agent_sessions SET project_id = NULL, project_chosen = false, is_worker = false",
		"DELETE FROM agent_projects",
		"DELETE FROM agent_project_folders",
	} {
		if _, err := b.fixture.Dependencies.Database.Exec(b.t.Context(), statement); err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *bench) ends(id string) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
}
