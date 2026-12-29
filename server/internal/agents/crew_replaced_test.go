package agents

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAReplacedManagerTakesNoNewsFromTheNextOne(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	waited := make(chan nodelink.AgentCrewAnswer, 1)
	go func() { waited <- b.use(workshop, b.manager, nodelink.CrewWaitForWorkers, nil) }()
	b.wantWaiting()
	next := b.startAt(workshop, shopFolder, map[string]any{"approvalPolicy": "edit"})
	b.deliver(next.ID, state(1, 1, stateWorking))
	project := "/agent-projects/" + b.session(b.manager.ID).ProjectID
	coretest.WantStatus(t, b.phone.Patch(project, map[string]any{"managerId": next.ID}).Code, http.StatusOK)
	select {
	case answer := <-waited:
		if !answer.Failed || answer.Text != errNotLeading.Error() {
			t.Fatalf("the replaced manager was answered with %+v", answer)
		}
	case <-time.After(until.Patience()):
		t.Fatal("the replaced manager still waits")
	}
	b.reports(attic, worker, said(2, "Done."), state(3, 1, stateIdle))
	answer := b.use(workshop, next, nodelink.CrewWaitForWorkers, nil)
	if answer.Failed {
		t.Fatalf("the next manager was refused: %s", answer.Text)
	}
	wantParts(t, answer.Text, "fix (", "ended its turn", "> Done.")
}
