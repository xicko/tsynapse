package settings

import (
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestTheOwnerChoosesWhatNewAgentsMayDo(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)
	want := func(byAgent, byNode map[string]string) {
		t.Helper()
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes())
		if !maps.Equal(plainPolicies(shown.AgentPolicies), byAgent) || !maps.Equal(plainPolicies(shown.AgentPolicyExceptions), byNode) {
			t.Fatalf("shown %v and %v, want %v and %v", shown.AgentPolicies, shown.AgentPolicyExceptions, byAgent, byNode)
		}
		if !maps.Equal(current.AgentPolicies, byAgent) || !maps.Equal(current.AgentPolicyExceptions, byNode) {
			t.Fatalf("used %v and %v, want %v and %v", current.AgentPolicies, current.AgentPolicyExceptions, byAgent, byNode)
		}
	}
	change := func(change map[string]any, status int) {
		t.Helper()
		coretest.WantStatus(t, api.Patch("/settings", change).Code, status)
	}
	want(nil, nil)
	change(map[string]any{"agentPolicies": map[string]string{"claude": "auto"}}, http.StatusOK)
	change(map[string]any{"agentPolicies": map[string]string{"codex": "edit"}, "agentPolicyExceptions": map[string]string{"n7": "ask"}}, http.StatusOK)
	want(map[string]string{"claude": "auto", "codex": "edit"}, map[string]string{"n7": "ask"})
	change(map[string]any{"wakeEnabled": false}, http.StatusOK)
	want(map[string]string{"claude": "auto", "codex": "edit"}, map[string]string{"n7": "ask"})
	for _, wrong := range []map[string]string{{"claude": "everything"}, {"claude": "bypassPermissions"}, {"": "ask"}, {strings.Repeat("n", longestName+1): "ask"}, {"a\x00b": "ask"}} {
		change(map[string]any{"agentPolicies": wrong}, http.StatusUnprocessableEntity)
		change(map[string]any{"agentPolicyExceptions": wrong}, http.StatusUnprocessableEntity)
	}
	change(map[string]any{"agentPolicies": map[string]string{"claude": "default"}, "agentPolicyExceptions": map[string]string{"n7": "default"}}, http.StatusOK)
	want(map[string]string{"codex": "edit"}, nil)

	var recorded []string
	for _, entry := range fixture.Audit.Entries() {
		if entry.Action == policiesAction {
			recorded = append(recorded, entry.Target)
		}
	}
	if got := strings.Join(recorded, ","); got != "claude auto,codex edit,n7 ask,claude default,n7 default" {
		t.Fatalf("the audit log has %q", got)
	}
}
