package vitals

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheLargestProgramsAreToldOnlyToTheOwner(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	told := nodelink.RunningPrograms{Items: []nodelink.RunningProgram{
		{Name: "browser", Processes: 12, Percent: 31.5, MemoryBytes: 3 << 30},
		{Name: "a\u202e\n" + strings.Repeat("b", 200), Processes: 1},
		{Name: "\u0000"},
	}}
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodRunningPrograms: func(string, any) (any, error) { return told, nil },
	}
	api := coretest.Serve(t, b.service, coretest.Caller)
	answer := api.Get("/devices/nDESK/running-programs")
	coretest.WantStatus(t, answer.Code, http.StatusOK)
	items := coretest.Decode[RunningPrograms](t, answer.Body.Bytes()).Items
	if len(items) != 2 || items[0] != (RunningProgram{Name: "browser", Processes: 12, Percent: 31.5, MemoryBytes: 3 << 30}) {
		t.Fatalf("the programs are %+v", items)
	}
	if want := "a" + strings.Repeat("b", nodelink.LongestProgramName-1); items[1].Name != want {
		t.Errorf("a name that hides something is shown as %q", items[1].Name)
	}
	b.fixture.Devices.Items[0].OwnerLogin = "you@example.com"
	coretest.WantStatus(t, api.Get("/devices/nDESK/running-programs").Code, http.StatusForbidden)
}

func TestOnlyTheOwnerEndsAProgramAndTheAuditHasNoName(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	var asked []any
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodEndProgram: func(_ string, body any) (any, error) {
			asked = append(asked, body)
			if len(asked) == 1 {
				return nodelink.ProgramEnded{Left: 2}, nil
			}
			return nodelink.ProgramEnded{}, nil
		},
	}
	api := coretest.Serve(t, b.service, coretest.Caller)
	const route = "/devices/nDESK/running-programs/stop"
	first := api.Post(route, map[string]any{"name": "browser"})
	coretest.WantStatus(t, first.Code, http.StatusOK)
	if left := coretest.Decode[ProgramEnded](t, first.Body.Bytes()).Left; left != 2 {
		t.Errorf("%d are left, want 2", left)
	}
	coretest.WantStatus(t, api.Post(route, map[string]any{"name": "browser", "force": true}).Code, http.StatusOK)
	b.fixture.Devices.Items[0].OwnerLogin = "you@example.com"
	coretest.WantStatus(t, api.Post(route, map[string]any{"name": "browser"}).Code, http.StatusForbidden)
	if want := []any{nodelink.EndProgram{Name: "browser"}, nodelink.EndProgram{Name: "browser", Force: true}}; !slices.Equal(asked, want) {
		t.Errorf("the computer was asked %+v", asked)
	}
	want := []coretest.AuditEntry{
		{Action: endAction, Target: "nDESK", Outcome: core.Failed},
		{Action: endAction + ".forced", Target: "nDESK", Outcome: core.Succeeded},
	}
	if entries := b.fixture.Audit.Entries(); !slices.Equal(entries, want) {
		t.Errorf("the audit log has %+v", entries)
	}
}
