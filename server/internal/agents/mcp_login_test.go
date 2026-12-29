package agents

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	loginID   = "0198d3c4-7a51-7cc3-9d3e-2f6a1f0b9c11"
	loginPage = "https://mcp.example.com/authorize?state=a"
)

func (b *bench) logsInTo(page string, failure error) *[]any {
	var asked []any
	b.fixture.Nodes.Handlers[nodelink.MethodAgentMCPLogin] = func(_ string, parameters any) (any, error) {
		asked = append(asked, parameters)
		return nodelink.AgentMCPLoginBegun{ID: loginID, Address: page}, failure
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentMCPLoginBack] = func(_ string, parameters any) (any, error) {
		asked = append(asked, parameters)
		return struct{}{}, failure
	}
	return &asked
}

func (b *bench) beginsLogin(name string) (int, []byte) {
	response := b.phone.Post("/agent-mcp-logins", map[string]any{"nodeId": workshop, "provider": "codex", "name": name})
	return response.Code, response.Body.Bytes()
}

func (b *bench) endsLogin(address string) int {
	return b.phone.Post("/agent-mcp-logins/"+loginID+"/answer", map[string]any{"nodeId": workshop, "address": address}).Code
}

func TestALoginToAnMCPServer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.logsInTo(loginPage, nil)
	code, body := b.beginsLogin("tickets")
	coretest.WantStatus(t, code, http.StatusCreated)
	if begun := coretest.Decode[AgentMCPLogin](t, body); begun != (AgentMCPLogin{ID: loginID, Address: loginPage, Host: "mcp.example.com"}) {
		t.Errorf("the phone got %+v", begun)
	}
	const back = "http://127.0.0.1:4711/callback?code=secret&state=a"
	coretest.WantStatus(t, b.endsLogin(back), http.StatusNoContent)
	if len(*asked) != 2 || (*asked)[0] != (nodelink.AgentMCPLoginWanted{Provider: "codex", Name: "tickets"}) || (*asked)[1] != (nodelink.AgentMCPLoginBack{ID: loginID, Address: back}) {
		t.Errorf("the computer was asked %+v", *asked)
	}
}

func TestALoginToAnMCPServerThatIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.logsInTo("javascript:alert(1)", nil)
	code, _ := b.beginsLogin("tickets")
	coretest.WantStatus(t, code, http.StatusInternalServerError)
	code, _ = b.beginsLogin(nodelink.OwnMCPServer)
	coretest.WantStatus(t, code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.endsLogin(strings.Repeat("x", nodelink.LongestMCPAddress+1)), http.StatusUnprocessableEntity)
	for code, want := range map[nodelink.Code]int{
		nodelink.CodeUnknownMethod: http.StatusConflict, nodelink.CodeNotFound: http.StatusNotFound, nodelink.CodeInvalid: http.StatusUnprocessableEntity,
	} {
		b.logsInTo(loginPage, nodelink.Errorf(code, "no"))
		coretest.WantStatus(t, b.endsLogin("http://127.0.0.1/"), want)
	}
}
