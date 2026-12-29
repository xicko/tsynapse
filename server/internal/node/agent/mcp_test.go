//go:build darwin || linux

package agent

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) mcpServers(provider string) nodelink.AgentMCPServers {
	b.t.Helper()
	var answer nodelink.AgentMCPServers
	if err := b.call(nodelink.MethodAgentMCPServers, nodelink.AgentMCPServersWanted{Provider: provider}, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func TestTheMCPServersOfAComputer(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) {
		executor.mcpPatience = mcpPatience{start: 2 * time.Second, look: 10 * time.Millisecond}
	})
	for name, kind := range map[string]string{
		"weather": agenttest.MCPGood, "gone": agenttest.MCPMissing, "Tickets": agenttest.MCPLogin, "resting": agenttest.MCPOff, "stuck": agenttest.MCPSilent,
	} {
		b.computer.MCPServer(name, kind)
	}
	look := map[string]nodelink.AgentMCPTool{
		claudeName: {Name: "look", ReadOnly: true}, codexName: {Name: "look", Title: "Look", About: "Looks around", ReadOnly: true},
	}
	for _, provider := range []string{claudeName, codexName} {
		answer := b.mcpServers(provider)
		want := []nodelink.AgentMCPServer{
			{Name: "gone", State: nodelink.MCPFailed, Reason: nodelink.MCPNoProgram},
			{Name: "resting", State: nodelink.MCPOff},
			{Name: "stuck", State: nodelink.MCPFailed, Reason: nodelink.MCPTooSlow},
			{Name: "Tickets", State: nodelink.MCPLogin, Host: "mcp.example.com"},
			{
				Name: "weather", Title: "A good one", Version: "1.2", State: nodelink.MCPReady,
				Tools: []nodelink.AgentMCPTool{{Name: "erase", Destructive: true}, look[provider]},
			},
		}
		if !reflect.DeepEqual(answer.Servers, want) || !answer.Complete {
			t.Errorf("%s has %+v", provider, answer)
		}
		if told, err := json.Marshal(answer); err != nil || strings.Contains(string(told), agenttest.SecretKey) {
			t.Errorf("the answer of %s holds a key: %s, %v", provider, told, err)
		}
	}
	if strings.Contains(b.log.String(), agenttest.SecretKey) {
		t.Error("the log holds a key")
	}
}

func TestAnMCPServerThatNeverAnswersIsNotLeftBehind(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) { executor.mcpPatience.start = time.Second })
	b.computer.MCPServer("stuck", agenttest.MCPSilent)
	if answer := b.mcpServers(codexName); len(answer.Servers) != 1 || answer.Servers[0].Reason != nodelink.MCPTooSlow {
		t.Fatalf("codex has %+v", answer)
	}
	if err := syscall.Kill(b.computer.ServerOfCodex(), 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("the server still runs: %v", err)
	}
}

func TestAComputerWithoutMCPServers(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		if answer := b.mcpServers(provider); answer.Servers == nil || len(answer.Servers) != 0 || !answer.Complete {
			t.Errorf("%s has %+v", provider, answer)
		}
	}
	if err := b.call(nodelink.MethodAgentMCPServers, nodelink.AgentMCPServersWanted{Provider: "other"}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("an unknown agent was asked: %v", err)
	}
}

func TestWhyAnMCPServerFailed(t *testing.T) {
	t.Parallel()
	for problem, want := range map[string]string{
		"ENOENT: no such file or directory, posix_spawn '/nowhere/server'":           nodelink.MCPNoProgram,
		"MCP startup failed: No such file or directory (os error 2)":                 nodelink.MCPNoProgram,
		"EACCES: permission denied, posix_spawn '/home/me/server'":                   nodelink.MCPNotRunnable,
		"MCP startup failed: Environment variable KEY for MCP server 'a' is not set": nodelink.MCPNoKey,
		"Connection closed": nodelink.MCPEnded,
		"MCP startup failed: timed out handshaking with MCP server after 10s: deadline has elapsed":        nodelink.MCPTooSlow,
		"Server rejected the configured Authorization header (HTTP 401). Check that the token is valid":    nodelink.MCPRefused,
		"unexpected server response: HTTP 403: no, when send initialize request":                           nodelink.MCPRefused,
		"MCP endpoint not found at https://mcp.example.com. Check the URL in your MCP config.":             nodelink.MCPWrongAddress,
		"SSE error: ECONNREFUSED: Unable to connect. Is the computer able to access the url?":              nodelink.MCPUnreachable,
		"getaddrinfo ENOTFOUND nowhere.invalid":                                                            nodelink.MCPUnreachable,
		"HTTP request failed: http/request failed: error sending request for url (http://127.0.0.1:9/mcp)": nodelink.MCPUnreachable,
		"Error POSTing to endpoint: no":                                                                    nodelink.MCPOther,
		"":                                                                                                 nodelink.MCPOther,
	} {
		if reason := mcpReason(problem); reason != want {
			t.Errorf("%q is %s, want %s", problem, reason, want)
		}
	}
}
