package load

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	workshop = "n7"
	attic    = "n8"
	cellar   = "n9"

	build = "0197c0de-0000-7000-8000-000000000001"
	chat  = "0197c0de-0000-7000-8000-000000000002"
	shop  = "0197c0de-0000-7000-8000-0000000000aa"

	gigabyte = 1 << 30
)

var now = time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

func read(t *testing.T, path string, answers map[string]nodelink.AgentLoad, refusals map[string]error) (list AgentLoadList, asked []string) {
	t.Helper()
	fixture := coretest.New(nil)
	fixture.Dependencies.Now = func() time.Time { return now }
	fixture.Projects[uuid.MustParse(build)] = uuid.MustParse(shop)
	fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: {cellar, workshop, attic}}
	fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodAgentLoad: func(nodeID string, _ any) (any, error) {
			return answers[nodeID], refusals[nodeID]
		},
	}
	response := coretest.Serve(t, New(fixture.Dependencies), coretest.Caller).Get(path)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	list = coretest.Decode[AgentLoadList](t, response.Body.Bytes())
	for _, item := range list.Items {
		asked = append(asked, item.NodeID)
	}
	return list, asked
}

func TestEachComputerTellsWhatItsAgentsAndEverythingElseTake(t *testing.T) {
	t.Parallel()
	list, _ := read(t, "/agent-load", map[string]nodelink.AgentLoad{
		workshop: {
			Processors: 10, OverMillis: 3000, Busy: 62.5, Memory: 16 * gigabyte, MemoryInUse: 9 * gigabyte,
			Sessions: []nodelink.AgentSessionLoad{
				{SessionID: build, Processor: 40.3, Memory: 3 * gigabyte, Processes: 12},
				{SessionID: chat, Processor: 0.4, Memory: gigabyte, Processes: 1},
			},
			Heavy: []nodelink.AgentHeavyWork{{SessionID: build, Command: "make", Runs: true, ForMillis: 60_000}, {Command: "make test", ForMillis: 5000}},
		},
		attic: {Processors: 4, OverMillis: 500, Busy: 10, Memory: 8 * gigabyte, MemoryInUse: 2 * gigabyte},
	}, map[string]error{cellar: nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.load is not supported here")})

	if len(list.Items) != 2 || list.Items[1].Sessions == nil || list.Items[1].Processor != (ProcessorLoad{Count: 4, Others: 10}) {
		t.Fatalf("the computers are %+v", list.Items)
	}
	busy := list.Items[0]
	if busy.NodeID != workshop || busy.Seconds != 3 || !busy.MeasuredAt.Equal(now) ||
		busy.Processor != (ProcessorLoad{Count: 10, Agents: 40.7, Others: 21.8}) ||
		busy.Memory != (MemoryLoad{Total: 16 * gigabyte, Agents: 4 * gigabyte, Others: 5 * gigabyte}) {
		t.Fatalf("a busy computer is told as %+v", busy)
	}
	if want := []SessionLoad{
		{SessionID: build, ProjectID: shop, Processor: 40.3, Memory: 3 * gigabyte, Processes: 12},
		{SessionID: chat, Processor: 0.4, Memory: gigabyte, Processes: 1},
	}; !slices.Equal(busy.Sessions, want) {
		t.Fatalf("the sessions are told as %+v", busy.Sessions)
	}
	if want := []HeavyWork{
		{SessionID: build, Command: "make", State: "running", Since: now.Add(-time.Minute)},
		{Command: "make test", State: "waiting", Since: now.Add(-5 * time.Second)},
	}; !slices.Equal(busy.Heavy, want) || list.Items[1].Heavy != nil {
		t.Fatalf("the heavy work is told as %+v", busy.Heavy)
	}
	if len(list.Problems) != 1 || list.Problems[0].NodeID != cellar || !list.Problems[0].Outdated {
		t.Fatalf("the problems are %+v", list.Problems)
	}
}

func TestNothingIsBelowZeroOrAboveTheWholeComputer(t *testing.T) {
	t.Parallel()
	list, _ := read(t, "/agent-load?nodeId="+workshop, map[string]nodelink.AgentLoad{
		workshop: {
			Processors: 2, Busy: 90, Memory: gigabyte, MemoryInUse: gigabyte / 4,
			Sessions: []nodelink.AgentSessionLoad{{Processor: 60, Memory: gigabyte / 2}, {Processor: 55}},
		},
	}, nil)
	if got := list.Items[0]; got.Processor.Agents != 100 || got.Processor.Others != 0 || got.Memory.Others != 0 {
		t.Fatalf("the computer is told as %+v", got)
	}
}

func TestOneComputerCanBeAskedAlone(t *testing.T) {
	t.Parallel()
	if _, asked := read(t, "/agent-load?nodeId="+attic, nil, nil); !slices.Equal(asked, []string{attic}) {
		t.Fatalf("asked %v", asked)
	}
	if list, asked := read(t, "/agent-load?nodeId=other", nil, nil); len(asked) != 0 || list.Items == nil || list.Problems == nil {
		t.Fatalf("a computer that is not connected is told as %+v", list)
	}
}
