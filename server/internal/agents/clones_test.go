package agents

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type attributed struct {
	core.Audit

	mutex   sync.Mutex
	callers map[string][]identity.Caller
}

func (a *attributed) Record(ctx context.Context, action, target string, outcome core.Outcome) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	caller, _ := identity.FromContext(ctx)
	a.callers[action] = append(a.callers[action], caller)
	return a.Audit.Record(ctx, action, target, outcome)
}

func (a *attributed) of(action string) []identity.Caller {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return slices.Clone(a.callers[action])
}

type cloningComputer struct {
	mutex  sync.Mutex
	asked  []nodelink.AgentClone
	atOnce int
	going  int
	goOn   chan error
}

func (c *cloningComputer) clone(_ string, parameters any) (any, error) {
	wanted, _ := parameters.(nodelink.AgentClone)
	c.mutex.Lock()
	c.asked = append(c.asked, wanted)
	c.going++
	c.atOnce = max(c.atOnce, c.going)
	c.mutex.Unlock()
	err := <-c.goOn
	c.mutex.Lock()
	c.going--
	c.mutex.Unlock()
	return nodelink.AgentFolderMade{Folder: wanted.Folder}, err
}

func (b *bench) clones() (states []string, last AgentCloneList) {
	b.t.Helper()
	response := b.phone.Get("/agent-clones")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	last = coretest.Decode[AgentCloneList](b.t, response.Body.Bytes())
	for _, one := range last.Items {
		states = append(states, one.State)
	}
	return states, last
}

func (b *bench) waitForClones(want ...string) {
	b.t.Helper()
	until.True(b.t, "the clones are so far", func() bool {
		states, _ := b.clones()
		return slices.Equal(states, want)
	})
}

func TestProjectsAreClonedOnAnotherComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	computer := &cloningComputer{goOn: make(chan error)}
	b.disks(map[string]disk{workshop: {"/work/app": repository("/work/app", sharedAddress), "/work/notes": {Kind: nodelink.PlaceFolder}}, attic: {}})
	b.fixture.Nodes.Handlers[nodelink.MethodAgentClone] = computer.clone
	shared, alone := b.session(b.startAt(workshop, "/work/app").ID).ProjectID, b.session(b.startAt(workshop, "/work/notes").ID).ProjectID
	audit := &attributed{Audit: b.service.audit, callers: map[string][]identity.Caller{}}
	b.service.audit = audit
	go b.service.keepCloning(t.Context())
	wanted := func(folders ...string) map[string]any {
		var projects []map[string]any
		for _, folder := range folders {
			projects = append(projects, map[string]any{"projectId": shared, "directory": folder})
		}
		return map[string]any{"nodeId": attic, "projects": projects}
	}

	b.onlyPhoneAllows()
	coretest.WantStatus(t, b.laptop.Post("/agent-clones", wanted("/code/app")).Code, http.StatusForbidden)
	b.wantAsked(cloneConsent, sharedAddress+": /code/app")
	if states, _ := b.clones(); states != nil {
		t.Fatalf("a computer began %q without the phone", states)
	}

	coretest.WantStatus(t, b.phone.Post("/agent-clones", map[string]any{"nodeId": attic, "projects": []map[string]any{{"projectId": alone, "directory": "/code/notes"}}}).Code, http.StatusConflict)
	coretest.WantStatus(t, b.phone.Post("/agent-clones", wanted("/code/a", "/code/a")).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Post("/agent-clones", wanted("/code/a", "/code/b", "/code/c")).Code, http.StatusAccepted)
	b.waitForClones(cloneGoes, cloneGoes, cloneWaits)
	coretest.WantStatus(t, b.phone.Post("/agent-clones", wanted("/code/a")).Code, http.StatusAccepted)
	computer.goOn <- nodelink.Errorf(nodelink.CodeForbidden, "Git on this computer has no login for example.com")
	computer.goOn <- nil
	computer.goOn <- nil
	until.True(t, "all clones end", func() bool {
		states, _ := b.clones()
		return !slices.Contains(states, cloneGoes) && !slices.Contains(states, cloneWaits)
	})
	states, last := b.clones()
	slices.Sort(states)
	if !slices.Equal(states, []string{cloneIsDone, cloneIsDone, cloneFailed}) || computer.atOnce != clonesAtOnce || len(computer.asked) != 3 || computer.asked[0].Address != sharedAddress {
		t.Fatalf("the clones are %+v, asked %+v, %d at once", last, computer.asked, computer.atOnce)
	}
	place := slices.IndexFunc(last.Items, func(one AgentClone) bool { return one.State == cloneFailed })
	if last.Items[place].Problem != "Git on this computer has no login for example.com" {
		t.Fatalf("the failed clone says %q", last.Items[place].Problem)
	}

	coretest.WantStatus(t, b.phone.Post("/agent-clones", wanted(last.Items[place].Directory)).Code, http.StatusAccepted)
	computer.goOn <- nil
	b.waitForClones(cloneIsDone, cloneIsDone, cloneIsDone)
	if by := audit.of(cloneAction); len(by) != 4 || slices.ContainsFunc(by, func(one identity.Caller) bool { return one.DeviceID != phone.DeviceID || one.Login != phone.Login }) {
		t.Errorf("the security log says that %+v cloned", by)
	}
	b.clock.advance(2 * cloneKeptFor)
	b.service.clones.ring()
	b.waitForClones()
}
