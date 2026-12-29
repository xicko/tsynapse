package agents

import (
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func mcpServersOf(provider string) string {
	return "/agent-mcp-servers?nodeId=" + workshop + "&provider=" + url.QueryEscape(provider)
}

func (b *bench) holdsMCPServers(told nodelink.AgentMCPServers, failure error) *[]string {
	var asked []string
	b.fixture.Nodes.Handlers[nodelink.MethodAgentMCPServers] = func(nodeID string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentMCPServersWanted)
		asked = append(asked, strings.Join(append([]string{nodeID, request.Provider}, request.Off...), " "))
		return told, failure
	}
	return &asked
}

func TestTheMCPServersOfANode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.holdsMCPServers(nodelink.AgentMCPServers{Complete: true, Servers: []nodelink.AgentMCPServer{
		{Name: "weather", Title: "The\nweather", Version: "1", State: "ready", Reason: "other", Tools: []nodelink.AgentMCPTool{{Name: "look", About: "a\u202eb", ReadOnly: true}}, MoreTools: 3},
		{Name: "tickets", TurnedOff: true, Fixed: true, State: "off", Host: "mcp.example.com", From: "account"},
		{Name: "gone", State: "failed", Reason: "a reason of tomorrow", From: "a place of tomorrow"},
		{Name: "strange", State: "a state of tomorrow"},
	}}, nil)
	response := b.phone.Get(mcpServersOf("codex"))
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != privateAnswer {
		t.Fatalf("the answer may be kept: %q", kept)
	}
	want := AgentMCPServerList{Complete: true, Items: []AgentMCPServer{
		{Name: "weather", Enabled: true, Title: "The weather", Version: "1", State: "ready", Tools: []AgentMCPTool{{Name: "look", About: "ab", ReadOnly: true}}, MoreTools: 3},
		{Name: "tickets", Fixed: true, State: "off", Host: "mcp.example.com", From: "account", Tools: []AgentMCPTool{}},
		{Name: "gone", Enabled: true, State: "failed", Reason: "other", From: "plugin", Tools: []AgentMCPTool{}},
		{Name: "strange", Enabled: true, State: "failed", Reason: "other", Tools: []AgentMCPTool{}},
	}}
	if list := coretest.Decode[AgentMCPServerList](t, response.Body.Bytes()); !reflect.DeepEqual(list, want) {
		t.Fatalf("the phone received %+v", list)
	}
	if !reflect.DeepEqual(*asked, []string{workshop + " codex"}) {
		t.Fatalf("asked was %q", *asked)
	}
}

func TestMCPServersThatCannotBeListed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	coretest.WantStatus(t, b.phone.Get(mcpServersOf("")).Code, http.StatusUnprocessableEntity)
	b.holdsMCPServers(nodelink.AgentMCPServers{}, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	coretest.WantStatus(t, b.phone.Get(mcpServersOf("claude")).Code, http.StatusConflict)
	b.holdsMCPServers(nodelink.AgentMCPServers{}, nodelink.Errorf(nodelink.CodeUnavailable, "codex does not list its MCP servers"))
	coretest.WantStatus(t, b.phone.Get(mcpServersOf("codex")).Code, http.StatusServiceUnavailable)
}

func (b *bench) chooseServers(provider string, enabled map[string]bool) int {
	b.t.Helper()
	return b.phone.Patch(mcpServersOf(provider), map[string]any{"enabled": enabled}).Code
}

func TestTheChoiceOfMCPServersReachesEverySession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.holdsMCPServers(nodelink.AgentMCPServers{Complete: true}, nil)
	coretest.WantStatus(t, b.chooseServers("claude", map[string]bool{"tickets": false, "claude.ai Notes": false, "weather": true}), http.StatusNoContent)
	coretest.WantStatus(t, b.chooseServers("codex", map[string]bool{"weather": false}), http.StatusNoContent)
	coretest.WantStatus(t, b.chooseServers("claude", map[string]bool{"tickets": true}), http.StatusNoContent)
	for _, provider := range []string{"claude", "codex"} {
		coretest.WantStatus(t, b.phone.Get(mcpServersOf(provider)).Code, http.StatusOK)
	}
	if want := []string{workshop + " claude claude.ai Notes", workshop + " codex weather"}; !reflect.DeepEqual(*asked, want) {
		t.Fatalf("the node was asked %q", *asked)
	}
	b.startOne()
	if started := b.node.started[0]; !reflect.DeepEqual(started.MCPServersOff, []string{"claude.ai Notes"}) {
		t.Fatalf("the session of %s started without %q", started.Provider, started.MCPServersOff)
	}
	if !slices.Contains(b.fixture.Events.Published(), events.SettingsUpdated) {
		t.Fatal("the other devices do not learn of the choice")
	}
}

func TestAChoiceOfMCPServersThatIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	for _, name := range []string{"", "a\x00", "a\nb", nodelink.OwnMCPServer, strings.Repeat("a", nodelink.LongestMCPName+1)} {
		coretest.WantStatus(t, b.chooseServers("codex", map[string]bool{name: false}), http.StatusUnprocessableEntity)
	}
	many := map[string]bool{}
	for number := range nodelink.MostMCPServersOff {
		many[strings.Repeat("a", number+1)[:min(number+1, 100)]+strings.Repeat("b", max(number-99, 0))] = false
	}
	coretest.WantStatus(t, b.chooseServers("codex", many), http.StatusNoContent)
	coretest.WantStatus(t, b.chooseServers("codex", map[string]bool{"one more": false}), http.StatusConflict)
	coretest.WantStatus(t, b.chooseServers("claude", map[string]bool{"one more": false}), http.StatusNoContent)
}
