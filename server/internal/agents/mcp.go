package agents

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const mcpTimeout = 40 * time.Second

var (
	mcpStates  = []string{nodelink.MCPReady, nodelink.MCPOff, nodelink.MCPLogin, nodelink.MCPFailed}
	mcpReasons = []string{
		nodelink.MCPNoProgram, nodelink.MCPNotRunnable, nodelink.MCPNoKey, nodelink.MCPEnded, nodelink.MCPTooSlow, nodelink.MCPRefused,
		nodelink.MCPWrongAddress, nodelink.MCPUnreachable, nodelink.MCPOther,
	}
	mcpOrigins = []string{nodelink.MCPFromPlugin, nodelink.MCPFromAccount, nodelink.MCPFromManager}

	errNoMCPServers = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "list the MCP servers of agents"))
)

type AgentMCPServersInput struct {
	NodeID   string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Provider string `query:"provider" required:"true" minLength:"1" maxLength:"32"`
}

type AgentMCPTool struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	About       string `json:"about,omitempty" doc:"What the tool says about itself, as plain text. Only Codex tells it"`
	ReadOnly    bool   `json:"readOnly" doc:"The server says that the tool changes nothing"`
	Destructive bool   `json:"destructive" doc:"The server says that the tool may destroy something"`
}

type AgentMCPServer struct {
	Name      string         `json:"name"`
	Title     string         `json:"title,omitempty" doc:"What the server calls itself"`
	Version   string         `json:"version,omitempty"`
	State     string         `json:"state" enum:"ready,off,login,failed" doc:"Whether an agent that starts now can use it. login: it waits until the owner logs in"`
	Reason    string         `json:"reason,omitempty" enum:"no_program,not_runnable,no_key,ended,too_slow,refused,wrong_address,unreachable,other" doc:"Why it failed. The text of the program stays on the computer, because it can hold a path or a key"`
	From      string         `json:"from,omitempty" enum:"plugin,account,organization" doc:"Where it comes from when the owner did not add it to the settings of the agent"`
	Host      string         `json:"host,omitempty" doc:"Where it is, without its path. Missing for a program on the computer"`
	Tools     []AgentMCPTool `json:"tools" nullable:"false"`
	MoreTools int            `json:"moreTools" doc:"How many tools it has beyond those listed"`
}

type AgentMCPServerList struct {
	Items    []AgentMCPServer `json:"items" nullable:"false"`
	Complete bool             `json:"complete" doc:"False when the computer has more servers than are listed"`
}

func (s *Service) registerMCPServers(api huma.API) {
	huma.Register(api, core.Operation("list-agent-mcp-servers", http.MethodGet, "/agent-mcp-servers", tag, "Start the MCP servers of the owner on a node once and list them with their tools", http.StatusOK), s.listMCPServers)
}

func (s *Service) listMCPServers(ctx context.Context, input *AgentMCPServersInput) (*PrivateOutput[AgentMCPServerList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	var found nodelink.AgentMCPServers
	err := s.call(ctx, mcpTimeout, input.NodeID, nodelink.MethodAgentMCPServers, nodelink.AgentMCPServersWanted{Provider: input.Provider}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errNoMCPServers
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	servers := found.Servers[:min(len(found.Servers), nodelink.MostMCPServers)]
	list := AgentMCPServerList{Items: make([]AgentMCPServer, 0, len(servers)), Complete: found.Complete && len(servers) == len(found.Servers)}
	for _, server := range servers {
		list.Items = append(list.Items, toMCPServer(server))
	}
	return &PrivateOutput[AgentMCPServerList]{CacheControl: privateAnswer, Body: list}, nil
}

func toMCPServer(told nodelink.AgentMCPServer) AgentMCPServer {
	tools := told.Tools[:min(len(told.Tools), nodelink.MostMCPTools)]
	server := AgentMCPServer{
		Name:      shorten.Line(told.Name, nodelink.LongestMCPName),
		Title:     shorten.Line(told.Title, nodelink.LongestMCPTitle),
		Version:   shorten.Line(told.Version, nodelink.LongestMCPTitle),
		State:     known(told.State, mcpStates, nodelink.MCPFailed),
		Reason:    known(told.Reason, mcpReasons, nodelink.MCPOther),
		From:      known(told.From, mcpOrigins, nodelink.MCPFromPlugin),
		Host:      shorten.Line(told.Host, nodelink.LongestMCPServerHost),
		Tools:     make([]AgentMCPTool, 0, len(tools)),
		MoreTools: max(told.MoreTools, 0) + len(told.Tools) - len(tools),
	}
	if server.State == "" {
		server.State = nodelink.MCPFailed
	}
	if server.State != nodelink.MCPFailed {
		server.Reason = ""
	} else if server.Reason == "" {
		server.Reason = nodelink.MCPOther
	}
	for _, tool := range tools {
		server.Tools = append(server.Tools, AgentMCPTool{
			Name:        shorten.Line(tool.Name, nodelink.LongestMCPName),
			Title:       shorten.Line(tool.Title, nodelink.LongestMCPTitle),
			About:       shorten.Line(tool.About, nodelink.LongestMCPToolAbout),
			ReadOnly:    tool.ReadOnly,
			Destructive: tool.Destructive,
		})
	}
	return server
}
