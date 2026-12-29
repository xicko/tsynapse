//go:build darwin || linux

package agent

import (
	"net/url"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const secretCode = "a-secret-code"

func (b *bench) beginsMCPLogin(provider, name string) (begun nodelink.AgentMCPLoginBegun, err error) {
	b.t.Helper()
	err = b.call(nodelink.MethodAgentMCPLogin, nodelink.AgentMCPLoginWanted{Provider: provider, Name: name}, &begun)
	return begun, err
}

func (b *bench) returnsFromLogin(id, address string) error {
	b.t.Helper()
	return b.call(nodelink.MethodAgentMCPLoginBack, nodelink.AgentMCPLoginBack{ID: id, Address: address}, nil)
}

func wayBackOf(t *testing.T, page string) string {
	t.Helper()
	address, err := url.Parse(page)
	if err != nil {
		t.Fatal(err)
	}
	return address.Query().Get("redirect_uri")
}

func TestALoginToAnMCPServerIsFinishedFromAnotherDevice(t *testing.T) {
	t.Parallel()
	for _, provider := range []string{claudeName, codexName} {
		b := startBench(t, nil)
		b.computer.MCPServer("tickets", agenttest.MCPLogin)
		begun, err := b.beginsMCPLogin(provider, "tickets")
		if err != nil {
			t.Fatal(err)
		}
		back := wayBackOf(t, begun.Address)
		good := back + "?code=" + secretCode + "&state=a-state"
		for name, address := range map[string]string{
			"nothing":           "",
			"another page":      "https://mcp.example.com/authorize?code=x&state=a-state",
			"another path":      strings.Replace(good, "/callback", "/other", 1),
			"another port":      strings.Replace(good, ":", ":1", 2),
			"another login":     back + "?code=x&state=other",
			"no answer":         back + "?state=a-state",
			"an endless answer": good + strings.Repeat("x", nodelink.LongestMCPAddress),
		} {
			if err := b.returnsFromLogin(begun.ID, address); !nodelink.HasCode(err, nodelink.CodeInvalid) {
				t.Errorf("%s takes %s: %v", provider, name, err)
			}
		}
		if err := b.returnsFromLogin("other", good); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Errorf("%s knows a login that did not begin: %v", provider, err)
		}
		if err := b.returnsFromLogin(begun.ID, " "+strings.TrimPrefix(good, "http://")+"&more=1\n"); err != nil {
			t.Errorf("%s does not log in: %v", provider, err)
		}
		if err := b.returnsFromLogin(begun.ID, good); err != nil {
			t.Errorf("%s forgets a login that is done: %v", provider, err)
		}
		if servers := b.mcpServers(provider).Servers; len(servers) != 1 || servers[0].State != nodelink.MCPReady {
			t.Errorf("%s has %+v after the login", provider, servers)
		}
		if strings.Contains(b.log.String(), secretCode) {
			t.Error("the log holds the answer of a login")
		}
	}
}

func TestALoginToAnMCPServerThatCannotBeFinished(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.MCPServer("elsewhere", agenttest.MCPLoginElsewhere)
	b.computer.MCPServer("strict", agenttest.MCPLoginRefused)
	for _, provider := range []string{claudeName, codexName} {
		if _, err := b.beginsMCPLogin(provider, "elsewhere"); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Errorf("%s sends a login to another computer: %v", provider, err)
		}
		if _, err := b.beginsMCPLogin(provider, crew.Name); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s logs in to our own server: %v", provider, err)
		}
		first, err := b.beginsMCPLogin(provider, "strict")
		if err != nil {
			t.Fatal(err)
		}
		second, err := b.beginsMCPLogin(provider, "strict")
		if err != nil {
			t.Fatal(err)
		}
		if err := b.returnsFromLogin(first.ID, wayBackOf(t, first.Address)+"?code=x&state=a-state"); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Errorf("%s keeps a login after another one began: %v", provider, err)
		}
		back := wayBackOf(t, second.Address)
		for _, answer := range []string{"?error=access_denied&state=a-state", "?code=x&state=a-state"} {
			if err := b.returnsFromLogin(second.ID, back+answer); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
				t.Errorf("%s logs in with %s: %v", provider, answer, err)
			}
		}
	}
}
