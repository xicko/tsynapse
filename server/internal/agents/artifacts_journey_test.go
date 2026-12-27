//go:build darwin || linux

package agents_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestADocumentOutsideOfTheFolderOpensInTheApp(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	folder := computer.Folder("app")
	s.startNode("workshop", computer)
	notes := filepath.Join(t.TempDir(), "plan.md")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(notes, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		later := time.Now().Add(time.Minute)
		if err := os.Chtimes(notes, later, later); err != nil {
			t.Fatal(err)
		}
	}
	write("# Two ways\n\nFirst this.")
	var started agents.AgentSessionList
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions", map[string]any{
		"prompt": "say I wrote `" + notes + "`", "targets": []agents.AgentTarget{target("workshop", "claude", folder)},
	}, &started), http.StatusCreated)
	id := started.Items[0].ID
	left := func(title string, reviewed bool) agents.AgentArtifact {
		t.Helper()
		var page core.Page[agents.AgentArtifact]
		until.True(t, title+" is in the list", func() bool {
			coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/artifacts", &page), http.StatusOK)
			return len(page.Items) == 1 && page.Items[0].Title == title && page.Items[0].Reviewed == reviewed
		})
		return page.Items[0]
	}
	document := left("Two ways", false)
	var opened agents.AgentPage
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/pages", map[string]any{"address": document.Address}, &opened), http.StatusOK)
	if !opened.Markdown || opened.Title != "Two ways" {
		t.Fatalf("the document is %+v", opened)
	}
	coretest.WantStatus(t, s.request(http.MethodPut, "/agent-artifacts/reviewed", map[string]any{"contentIds": []string{opened.ID}}, nil), http.StatusNoContent)
	left("Two ways", true)
	s.waitForState(id, "idle")
	write("# Three ways")
	coretest.WantStatus(t, s.say(id, "say It is shorter now: `"+notes+"`"), http.StatusAccepted)
	left("Three ways", false)
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/pages", map[string]any{"address": filepath.Join(filepath.Dir(notes), "other.md")}, nil), http.StatusNotFound)
}
