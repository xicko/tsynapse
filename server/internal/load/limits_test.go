package load

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type limitBench struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	api     humatest.TestAPI
	mutex   sync.Mutex
	told    []nodelink.AgentLimitChoice
	answer  func() (any, error)
}

func newLimitBench(t *testing.T, nodes ...string) *limitBench {
	t.Helper()
	database := databasetest.New(t)
	for _, node := range nodes {
		_, err := database.Exec(t.Context(), "INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) VALUES ($1, $1, '1', 'linux', 'amd64', '{agent}', now())", node)
		if err != nil {
			t.Fatal(err)
		}
	}
	b := &limitBench{t: t, fixture: coretest.New(database)}
	b.fixture.Dependencies.Now = func() time.Time { return now }
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodAgentLimit: func(_ string, parameters any) (any, error) {
			choice, _ := parameters.(nodelink.AgentLimitChoice)
			b.mutex.Lock()
			b.told = append(b.told, choice)
			b.mutex.Unlock()
			if b.answer != nil {
				return b.answer()
			}
			return nodelink.AgentLimitState{Percent: 100, Automatic: choice.Percent == nil}, nil
		},
	}
	b.service = New(b.fixture.Dependencies)
	b.api = coretest.Serve(t, b.service, coretest.Caller)
	return b
}

func (b *limitBench) set(node string, body map[string]any) ChangedAgentLoadLimit {
	b.t.Helper()
	response := b.api.Put("/agent-load-limits/"+node, body)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[ChangedAgentLoadLimit](b.t, response.Body.Bytes())
}

func (b *limitBench) wanted(node string) nodelink.AgentLimitChoice {
	b.t.Helper()
	told, err := b.service.LinkHandlers(node)[nodelink.MethodAgentLimitWanted](context.Background(), nil, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	choice, _ := told.(nodelink.AgentLimitChoice)
	return choice
}

func (b *limitBench) list() []AgentLoadLimit {
	b.t.Helper()
	response := b.api.Get("/agent-load-limits")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentLoadLimitList](b.t, response.Body.Bytes()).Items
}

func TestALimitIsKeptAndToldToItsComputer(t *testing.T) {
	t.Parallel()
	b := newLimitBench(t, workshop, attic)
	if b.wanted(workshop).Percent != nil || len(b.list()) != 0 {
		t.Fatal("without a choice there is a limit")
	}
	if changed := b.set(workshop, map[string]any{"percent": 40}); !changed.Holds || *changed.Percent != 40 || !changed.ChangedAt.Equal(now) {
		t.Fatalf("the answer is %+v", changed)
	}
	if len(b.told) != 1 || *b.told[0].Percent != 40 || *b.wanted(workshop).Percent != 40 || b.wanted(attic).Percent != nil {
		t.Fatalf("the computer was told %+v", b.told)
	}
	if !slices.Contains(b.fixture.Events.Published(), events.AgentLimitsUpdated) {
		t.Fatal("no app hears of the limit")
	}
	if paused, err := b.service.PausedNodes(t.Context()); err != nil || len(paused) != 0 {
		t.Fatalf("PausedNodes() = %v, %v", paused, err)
	}
	b.set(attic, map[string]any{"percent": 0})
	if paused, err := b.service.PausedNodes(t.Context()); err != nil || !slices.Equal(paused, []string{attic}) {
		t.Fatalf("PausedNodes() = %v, %v", paused, err)
	}
	if limits := b.list(); len(limits) != 2 || limits[0].NodeID != workshop || *limits[1].Percent != 0 {
		t.Fatalf("the limits are %+v", limits)
	}
	if changed := b.set(attic, map[string]any{}); changed.Percent != nil || b.wanted(attic).Percent != nil || len(b.list()) != 1 {
		t.Fatalf("back to automatic the answer is %+v", changed)
	}
}

func TestALimitThatDoesNotHoldSaysWhy(t *testing.T) {
	t.Parallel()
	b := newLimitBench(t, workshop)
	for name, test := range map[string]struct {
		answer func() (any, error)
		want   string
	}{
		"away":    {func() (any, error) { return nil, nodelink.ErrDisconnected }, ""},
		"old":     {func() (any, error) { return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown") }, "tsynapse on this computer is too old to limit agents"},
		"off":     {func() (any, error) { return nil, nil }, "limits for agents are turned off on this computer"},
		"refused": {func() (any, error) { return nodelink.AgentLimitState{Problem: "no"}, nil }, "no"},
		"broken":  {func() (any, error) { return nil, nodelink.Errorf(nodelink.CodeInternal, "secret") }, "the computer did not take the limit"},
	} {
		b.answer = test.answer
		if changed := b.set(workshop, map[string]any{"percent": 30}); changed.Holds || changed.Problem != test.want || *changed.Percent != 30 {
			t.Errorf("%s: %+v", name, changed)
		}
	}
	for path, want := range map[string]int{"/agent-load-limits/" + cellar: http.StatusNotFound, "/agent-load-limits/" + workshop: http.StatusUnprocessableEntity} {
		percent := 30
		if want == http.StatusUnprocessableEntity {
			percent = 101
		}
		coretest.WantStatus(t, b.api.Put(path, map[string]any{"percent": percent}).Code, want)
	}
}

func (b *limitBench) all(method string) []ChangedAgentLoadLimit {
	b.t.Helper()
	response := b.api.Do(method, "/agent-pause")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[ChangedAgentLoadLimitList](b.t, response.Body.Bytes()).Items
}

func TestAllAgentsArePausedAndGoOnWithTheirFormerLimits(t *testing.T) {
	t.Parallel()
	const barn, server = "n10", "n11"
	b := newLimitBench(t, workshop, attic, cellar, barn, server)
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE nodes SET capabilities = '{wake}' WHERE id = $1", server); err != nil {
		t.Fatal(err)
	}
	b.set(workshop, map[string]any{"percent": 40})
	b.set(cellar, map[string]any{"percent": 0})

	if paused := b.all(http.MethodPut); len(paused) != 3 || !paused[0].Holds || *paused[0].Percent != 0 || paused[0].PausedAt == nil {
		t.Fatalf("the pause changed %+v", paused)
	}
	if again := b.all(http.MethodPut); len(again) != 0 {
		t.Fatalf("a second pause changed %+v", again)
	}
	for _, node := range []string{workshop, attic, cellar, barn} {
		if percent := b.wanted(node).Percent; percent == nil || *percent != 0 {
			t.Fatalf("%s is to have the limit %v during the pause", node, percent)
		}
	}
	if b.wanted(server).Percent != nil {
		t.Fatal("a computer without agents was paused")
	}

	b.set(barn, map[string]any{"percent": 0})
	if resumed := b.all(http.MethodDelete); len(resumed) != 2 {
		t.Fatalf("going on changed %+v", resumed)
	}
	if percent := b.wanted(workshop).Percent; percent == nil || *percent != 40 {
		t.Fatalf("the chosen limit came back as %v", percent)
	}
	if b.wanted(attic).Percent != nil {
		t.Fatal("a computer that chose by itself has a limit after the pause")
	}
	for _, node := range []string{cellar, barn} {
		if percent := b.wanted(node).Percent; percent == nil || *percent != 0 {
			t.Fatalf("%s was paused by hand and goes on with %v", node, percent)
		}
	}
	if resumed := b.all(http.MethodDelete); len(resumed) != 0 {
		t.Fatalf("going on twice changed %+v", resumed)
	}
}

func TestARuleHearsWhichComputersDidNotPause(t *testing.T) {
	t.Parallel()
	b := newLimitBench(t, workshop, attic)
	if err := b.service.PauseAgents(t.Context()); err != nil || *b.wanted(attic).Percent != 0 {
		t.Fatalf("PauseAgents() = %v", err)
	}
	if err := b.service.ResumeAgents(t.Context()); err != nil || b.wanted(attic).Percent != nil {
		t.Fatalf("ResumeAgents() = %v", err)
	}
	b.answer = func() (any, error) { return nil, nil }
	if err := b.service.PauseAgents(t.Context()); err == nil || err.Error() != "2 of 2 computers did not do it" {
		t.Fatalf("PauseAgents() = %v", err)
	}
}

func TestAPauseReachesAComputerThatIsAway(t *testing.T) {
	t.Parallel()
	b := newLimitBench(t, workshop)
	b.answer = func() (any, error) { return nil, nodelink.ErrDisconnected }
	if paused := b.all(http.MethodPut); len(paused) != 1 || paused[0].Holds || paused[0].Problem != "" {
		t.Fatalf("the pause says %+v", paused)
	}
	if percent := b.wanted(workshop).Percent; percent == nil || *percent != 0 {
		t.Fatalf("a computer that comes back is told %v", percent)
	}
	if limits := b.list(); len(limits) != 1 || limits[0].PausedAt == nil {
		t.Fatalf("the limits are %+v", limits)
	}
}

func TestAComputerThatCannotPauseIsNotCalledPaused(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]func() (any, error){
		"old": func() (any, error) { return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown") },
		"off": func() (any, error) { return nil, nil },
	} {
		b := newLimitBench(t, workshop)
		b.set(workshop, map[string]any{"percent": 40})
		b.answer = answer
		if told := b.all(http.MethodPut); len(told) != 1 || told[0].Holds || told[0].Problem == "" || told[0].PausedAt != nil || *told[0].Percent != 40 {
			t.Errorf("%s: the pause says %+v", name, told)
		}
		if paused, err := b.service.PausedNodes(t.Context()); err != nil || len(paused) != 0 {
			t.Errorf("%s: PausedNodes() = %v, %v", name, paused, err)
		}
		if resumed := b.all(http.MethodDelete); len(resumed) != 0 {
			t.Errorf("%s: going on changed %+v", name, resumed)
		}
	}
}
