package agents

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func mcpServersOf(nodeID, provider string) string {
	return "/agent-mcp-servers?nodeId=" + url.QueryEscape(nodeID) + "&provider=" + url.QueryEscape(provider)
}

func (b *bench) holdsMCPServers(told nodelink.AgentMCPServers, failure error) *[]string {
	var asked []string
	b.fixture.Nodes.Handlers[nodelink.MethodAgentMCPServers] = func(nodeID string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentMCPServersWanted)
		asked = append(asked, nodeID+" "+request.Provider)
		return told, failure
	}
	return &asked
}

func TestTheMCPServersOfANode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.holdsMCPServers(nodelink.AgentMCPServers{Complete: true, Servers: []nodelink.AgentMCPServer{
		{Name: "weather", Title: "Wea\nther", Version: "1", State: "ready", Reason: "other", Tools: []nodelink.AgentMCPTool{{Name: "look", About: "a\u202eb", ReadOnly: true}}, MoreTools: 3},
		{Name: "tickets", State: "login", Host: "mcp.example.com", From: "account"},
		{Name: "gone", State: "failed", Reason: "a reason of tomorrow", From: "a place of tomorrow"},
		{Name: "strange", State: "a state of tomorrow"},
	}}, nil)
	response := b.phone.Get(mcpServersOf(workshop, "codex"))
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != privateAnswer {
		t.Fatalf("the answer may be kept: %q", kept)
	}
	want := AgentMCPServerList{Complete: true, Items: []AgentMCPServer{
		{Name: "weather", Title: "Wea ther", Version: "1", State: "ready", Tools: []AgentMCPTool{{Name: "look", About: "ab", ReadOnly: true}}, MoreTools: 3},
		{Name: "tickets", State: "login", Host: "mcp.example.com", From: "account", Tools: []AgentMCPTool{}},
		{Name: "gone", State: "failed", Reason: "other", From: "plugin", Tools: []AgentMCPTool{}},
		{Name: "strange", State: "failed", Reason: "other", Tools: []AgentMCPTool{}},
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
	coretest.WantStatus(t, b.phone.Get(mcpServersOf(workshop, "other")).Code, http.StatusUnprocessableEntity)
	b.holdsMCPServers(nodelink.AgentMCPServers{}, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	coretest.WantStatus(t, b.phone.Get(mcpServersOf(workshop, "claude")).Code, http.StatusConflict)
	b.holdsMCPServers(nodelink.AgentMCPServers{}, nodelink.Errorf(nodelink.CodeUnavailable, "codex does not list its MCP servers"))
	coretest.WantStatus(t, b.phone.Get(mcpServersOf(workshop, "codex")).Code, http.StatusServiceUnavailable)
}
