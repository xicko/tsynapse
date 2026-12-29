package agents

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mcpLoginAction  = "agent.mcp_login"
	mcpLoginTimeout = 60 * time.Second
)

var errNoMCPLogin = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "log in to the MCP servers of agents"))

type BeginAgentMCPLoginInput struct {
	Body struct {
		NodeID   string `json:"nodeId" minLength:"1" maxLength:"64"`
		Provider string `json:"provider" minLength:"1" maxLength:"32"`
		Name     string `json:"name" minLength:"1" maxLength:"200"`
	}
}

type AgentMCPLogin struct {
	ID      string `json:"id" format:"uuid"`
	Address string `json:"address" doc:"The page of the server on which the owner logs in. It ends at an address of the computer, which another device cannot open"`
	Host    string `json:"host"`
}

type EndAgentMCPLoginInput struct {
	LoginID string `path:"loginId" format:"uuid"`
	Body    struct {
		NodeID  string `json:"nodeId" minLength:"1" maxLength:"64"`
		Address string `json:"address" minLength:"1" maxLength:"8192" doc:"Where the browser arrived at the end of the login"`
	}
}

func (s *Service) registerMCPLogins(api huma.API) {
	huma.Register(api, core.Operation("begin-agent-mcp-login", http.MethodPost, "/agent-mcp-logins", tag, "Begin to log in to an MCP server on a node. Another login that waits there ends", http.StatusCreated), s.beginMCPLogin)
	huma.Register(api, core.Operation("end-agent-mcp-login", http.MethodPost, "/agent-mcp-logins/{loginId}/answer", tag, "Hand the end of a login in the browser to the agent that began it", http.StatusNoContent), s.endMCPLogin)
}

func (s *Service) beginMCPLogin(ctx context.Context, input *BeginAgentMCPLoginInput) (*PrivateOutput[AgentMCPLogin], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	if !isMCPServerName(input.Body.Name) {
		return nil, errBadMCPServer
	}
	var begun nodelink.AgentMCPLoginBegun
	wanted := nodelink.AgentMCPLoginWanted{Provider: input.Body.Provider, Name: input.Body.Name}
	if err := s.call(ctx, mcpLoginTimeout, input.Body.NodeID, nodelink.MethodAgentMCPLogin, wanted, &begun); err != nil {
		return nil, mcpLoginProblem(err)
	}
	page, err := url.Parse(begun.Address)
	if err != nil || page.Scheme != "https" || page.Host == "" {
		return nil, core.NodeError(errors.New("the computer named no page to log in"))
	}
	return &PrivateOutput[AgentMCPLogin]{CacheControl: privateAnswer, Body: AgentMCPLogin{ID: begun.ID, Address: begun.Address, Host: page.Host}}, nil
}

func (s *Service) endMCPLogin(ctx context.Context, input *EndAgentMCPLoginInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	answer := nodelink.AgentMCPLoginBack{ID: input.LoginID, Address: input.Body.Address}
	err := s.call(ctx, mcpLoginTimeout, input.Body.NodeID, nodelink.MethodAgentMCPLoginBack, answer, nil)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	s.record(ctx, mcpLoginAction, input.Body.NodeID, outcome)
	return nil, mcpLoginProblem(err)
}

func mcpLoginProblem(err error) error {
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return errNoMCPLogin
	}
	return core.NodeError(err)
}
