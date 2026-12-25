package crew

import (
	"context"
	"net/http"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/xicko/tsynapse/server/internal/node/agent/loopback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	Name = "tsynapse"

	page      = "/crew"
	variable  = "AGENT_CREW_TOKEN"
	bodyLimit = 1 << 20
)

type Ask func(ctx context.Context, tool string, arguments any) (nodelink.AgentCrewAnswer, error)

type Desk struct {
	ask    Ask
	agents *mcp.Server
	page   *loopback.Page

	mutex sync.Mutex
	role  string
}

func Open(role string, ask Ask) (*Desk, error) {
	opened := &Desk{ask: ask, agents: mcp.NewServer(
		&mcp.Implementation{Name: Name, Version: version.Current()},
		&mcp.ServerOptions{Instructions: words[role], Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{ListChanged: true}}},
	)}
	opened.Offer(role)
	served, err := loopback.Open(page, variable, mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return opened.agents }, &mcp.StreamableHTTPOptions{MaxRequestBodyBytes: bodyLimit},
	))
	if err != nil {
		return nil, err
	}
	opened.page = served
	return opened, nil
}

func (d *Desk) Offer(role string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if role == d.role {
		return
	}
	for _, old := range tools[d.role] {
		d.agents.RemoveTools(old.name)
	}
	for _, added := range tools[role] {
		added.offer(d)
	}
	d.role = role
}

func (d *Desk) Address() string {
	return d.page.Address()
}

func (d *Desk) Variable() string {
	return d.page.Variable()
}

func (d *Desk) Environment() string {
	return d.page.Environment()
}

func (d *Desk) Close() {
	d.page.Close()
}

func (d *Desk) pass(ctx context.Context, tool string, arguments any) *mcp.CallToolResult {
	answer, err := d.ask(ctx, tool, arguments)
	if err != nil {
		answer = nodelink.AgentCrewAnswer{Text: err.Error(), Failed: true}
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: answer.Text}}, IsError: answer.Failed}
}
