package vitals

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestWhatDidNotComeBackIsAProblemUntilItRuns(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	tell := func(told string) error {
		_, err := b.service.LinkHandlers("nDESK")[nodelink.MethodNotBack](t.Context(), json.RawMessage(told), nil)
		return err
	}
	if _, err := b.service.lookWhatIsMissing(t.Context()); !errors.Is(err, core.ErrTooEarly) {
		t.Fatalf("right after the start it says %v", err)
	}
	b.now = b.now.Add(computersLinkAgain + time.Second)
	if findings, err := b.service.lookWhatIsMissing(t.Context()); err != nil || len(findings) != 0 {
		t.Fatalf("a computer that said nothing gives %+v, %v", findings, err)
	}
	for _, step := range []struct {
		told, title string
	}{
		{`{"count":2,"since":"2026-12-26T12:00:00Z"}`, "2 things did not start again on desk"},
		{`{"count":1,"since":"2026-12-26T12:00:00Z"}`, "One thing did not start again on desk"},
		{`{"count":0}`, ""},
	} {
		if err := tell(step.told); err != nil {
			t.Fatal(err)
		}
		findings, err := b.service.lookWhatIsMissing(t.Context())
		if err != nil || len(findings) != 1 || findings[0].Title.String() != step.title || (findings[0].Level > 0) != (step.title != "") {
			t.Errorf("%s gives %+v, %v", step.told, findings, err)
		}
	}
	if err := tell(`{"count":-1}`); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("a number below nothing is %v", err)
	}
}

func TestOnlyTheOwnerSeesAndStartsWhatIsMissing(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	since := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	var chosen []string
	choose := func(method string) coretest.NodeHandler {
		return func(_ string, body any) (any, error) {
			chosen = append(chosen, method+" "+body.(nodelink.NotBackChoice).ID)
			if body.(nodelink.NotBackChoice).ID == "gone" {
				return nil, nodelink.Errorf(nodelink.CodeNotFound, "this runs again")
			}
			return struct{}{}, nil
		}
	}
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodNotBackList: func(string, any) (any, error) {
			return nodelink.NotBackList{Since: since, Items: []nodelink.NotBackThing{
				{ID: "tmux:work", Kind: "tmux", Name: "work\u202e", Windows: []string{"edit"}, CanStart: true},
				{ID: "port:3000", Kind: "port", Name: "node", Port: 3000},
			}}, nil
		},
		nodelink.MethodStartAgain: choose("start"),
		nodelink.MethodLeaveOff:   choose("leave"),
	}
	api := coretest.Serve(t, b.service, coretest.Caller)
	const route = "/devices/nDESK/not-back"
	list := coretest.Decode[NotBackList](t, api.Get(route).Body.Bytes())
	if len(list.Items) != 2 || list.RestartedAt == nil || !list.RestartedAt.Equal(since) || list.Items[0].Name != "work" || !list.Items[0].CanStart || *list.Items[1].Port != 3000 {
		t.Fatalf("the list is %+v", list)
	}
	coretest.WantStatus(t, api.Post(route+"/start", map[string]any{"id": "tmux:work"}).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Post(route+"/start", map[string]any{"id": "gone"}).Code, http.StatusNotFound)
	coretest.WantStatus(t, api.Post(route+"/leave", map[string]any{"id": "port:3000"}).Code, http.StatusNoContent)
	if want := []string{"start tmux:work", "start gone", "leave port:3000"}; !slices.Equal(chosen, want) {
		t.Errorf("the computer was asked for %v, want %v", chosen, want)
	}
	want := []coretest.AuditEntry{
		{Action: startAgainAction, Target: "nDESK", Outcome: core.Succeeded},
		{Action: startAgainAction, Target: "nDESK", Outcome: core.Failed},
	}
	if entries := b.fixture.Audit.Entries(); !slices.Equal(entries, want) {
		t.Errorf("the audit log has %+v", entries)
	}
	b.fixture.Devices.Items[0].OwnerLogin = "you@example.com"
	coretest.WantStatus(t, api.Get(route).Code, http.StatusForbidden)
	for _, end := range []string{"/start", "/leave"} {
		coretest.WantStatus(t, api.Post(route+end, map[string]any{"id": "tmux:work"}).Code, http.StatusForbidden)
	}
}
