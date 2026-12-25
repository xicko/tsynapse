package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	crewPatience   = 15 * time.Second
	claudeCrewRule = "mcp__" + crew.Name + "__*"
)

var (
	errHubAway    = errors.New("the hub cannot be reached at the moment, try again later")
	errHubUnclear = errors.New("the hub did not confirm this, so nobody knows whether it was done. Look at the list of workers before you do it again")
)

func (s *session) openCrew(request nodelink.AgentStart) *crew.Desk {
	if request.Crew == "" || request.ApprovalPolicy == policyReadOnly {
		return nil
	}
	opened, err := crew.Open(request.Crew, s.askCrew)
	if err != nil {
		s.logger.Warn("an agent starts without the tools of its project", "session", s.id, "error", err)
		return nil
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.crew = opened
	return opened
}

func (s *session) closeCrew() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.crew != nil {
		s.crew.Close()
		s.crew = nil
	}
}

func (s *session) offerCrew(role string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.crew == nil {
		return errNotRunning
	}
	s.crew.Offer(role)
	return nil
}

func (s *session) askCrew(ctx context.Context, tool string, arguments any) (nodelink.AgentCrewAnswer, error) {
	encoded, err := json.Marshal(arguments)
	if err != nil {
		return nodelink.AgentCrewAnswer{}, fmt.Errorf("read what the agent wants: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, nodelink.LongestCrewCall)
	defer cancel()
	defer context.AfterFunc(s.context, cancel)()
	return s.hub.askCrew(ctx, nodelink.AgentCrewAsk{SessionID: s.id, Run: s.run, Tool: tool, Arguments: encoded})
}

func (h *hubLink) askCrew(ctx context.Context, asked nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
	reaching, cancel := context.WithTimeout(ctx, crewPatience)
	defer cancel()
	hub, err := h.wait(reaching)
	if err != nil {
		return nodelink.AgentCrewAnswer{}, errHubAway
	}
	var answer nodelink.AgentCrewAnswer
	err = hub.Call(ctx, nodelink.MethodAgentCrew, asked, &answer)
	var refused *nodelink.Error
	switch {
	case err == nil:
		return answer, nil
	case errors.As(err, &refused) && isRefusal(err):
		return nodelink.AgentCrewAnswer{Text: refused.Message, Failed: true}, nil
	default:
		return nodelink.AgentCrewAnswer{}, errHubUnclear
	}
}

func (e *Executor) changeCrewRole(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentCrewRole
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the role is not valid")
	}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return nil, errNotRunning
	}
	return nil, running.offerCrew(request.Role)
}

func (r run) claudeCrew() []string {
	if r.crew == nil {
		return nil
	}
	return []string{"--mcp-config", `{"mcpServers":{"` + crew.Name + `":{"type":"http","url":"` + r.crew.Address() +
		`","headers":{"Authorization":"Bearer ${` + r.crew.Variable() + `}"}}}}`}
}

func (r run) codexCrew() []string {
	server := "mcp_servers." + crew.Name
	return []string{
		"--config", server + ".url=" + tomlText(r.crew.Address()),
		"--config", server + ".bearer_token_env_var=" + tomlText(r.crew.Variable()),
		"--config", fmt.Sprintf("%s.tool_timeout_sec=%d", server, int(nodelink.LongestCrewCall.Seconds())),
	}
}
