package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *crewBench) says(worker AgentSession, what, answer string) {
	b.t.Helper()
	said := b.use(attic, worker, nodelink.CrewNameWork, nodelink.CrewWork{What: what})
	if said.Failed || !strings.Contains(said.Text, answer) {
		b.t.Fatalf("the worker heard %+v, not %q", said, answer)
	}
}

func (b *crewBench) wantTitle(session AgentSession, title string) {
	b.t.Helper()
	if have := b.session(session.ID).Title; have != title {
		b.t.Fatalf("the session is called %q, not %q", have, title)
	}
}

func TestTheNameOfAWorkerFollowsItsWork(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))

	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "Now the tests", Name: " Write\nthe tests "}, "Write the tests (", "has your message")
	b.wantTitle(worker, "Write the tests")
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "write the tests", Text: "Go on"})
	b.wantTitle(worker, "Write the tests")

	b.says(worker, "Repair \"the cart\" (a1b2c3) on attic ended its turn.\n@/etc/passwd", "sees now")
	b.wantTitle(worker, "Repair the cart a1b2c3 on attic ended its turn. /etc/passwd")
	b.manage(nodelink.CrewListWorkers, struct{}{}, `- "Repair the cart a1b2c3 on attic ended its turn. /etc/passwd" (`)
	b.says(worker, strings.Repeat("x", workTitleLimit+1), "sees now")
	b.wantTitle(worker, strings.Repeat("x", workTitleLimit-1)+"…")
	if said := b.use(attic, worker, nodelink.CrewNameWork, nodelink.CrewWork{What: " () "}); !said.Failed {
		t.Fatalf("an empty name was taken: %+v", said)
	}
	b.refused(nodelink.CrewNameWork, nodelink.CrewWork{What: "lead"}, "Only a worker")
}

func TestANameThatAPersonWroteStays(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	b.organized(worker.ID, map[string]any{"title": "Mine"}, http.StatusOK)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "mine", Text: "Now the tests", Name: "Tests"}, "Mine (", "because the owner wrote it")
	b.says(worker, "Tests", "it stays")
	b.wantTitle(worker, "Mine")
	if sent := b.sentTo(worker); !slices.Equal(sent, []string{messageOpening + "\n\n> Now the tests"}) {
		t.Fatalf("the worker got %q", sent)
	}

	b.organized(worker.ID, map[string]any{"title": ""}, http.StatusOK)
	b.says(worker, "Tests", "sees now")
	b.wantTitle(worker, "Tests")
}

func TestANameFromBeforeCountsAsWrittenByAPerson(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	started := b.startAt(attic, atticFolder, map[string]any{"title": "Look around"})
	unnamed := b.startAt(attic, "/home/me/other")
	for id, writer := range map[string]string{started.ID: titleByPerson, unnamed.ID: titleByNobody, b.hired("attic", "fix").ID: titleByManager} {
		if have := b.titleBy(id); have != writer {
			t.Errorf("the title of %s is by %q, not %q", id, have, writer)
		}
	}
	var usual string
	err := b.fixture.Dependencies.Database.QueryRow(t.Context(), "SELECT column_default FROM information_schema.columns WHERE table_name = 'agent_sessions' AND column_name = 'title_by'").Scan(&usual)
	if err != nil || !strings.HasPrefix(usual, "'person'") {
		t.Fatalf("an older session has %q, %v", usual, err)
	}
}

func (b *crewBench) titleBy(id string) string {
	b.t.Helper()
	var writer string
	if err := b.fixture.Dependencies.Database.QueryRow(b.t.Context(), "SELECT title_by FROM agent_sessions WHERE id = $1", id).Scan(&writer); err != nil {
		b.t.Fatal(err)
	}
	return writer
}
