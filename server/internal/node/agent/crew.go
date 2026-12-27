package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	crewPatience    = 15 * time.Second
	longestCrewTool = nodelink.LongestAnswer + nodelink.LongestCrewCall + nodelink.LongestCommandCall
	claudeCrewTool  = "mcp__" + crew.Name + "__"
	claudeCrewRule  = claudeCrewTool + "*"
)

var (
	errHubAway      = errors.New("the hub cannot be reached at the moment, try again later")
	errTurnStopped  = errors.New("this turn was stopped")
	errAskedInVain  = errors.New("something changed while the owner was asked, so the yes no longer fits. Look at the list and try again")
	errHubUnclear   = errors.New("the hub did not confirm this, so nobody knows whether it was done. Look at the list of workers, or at the device, before you do it again")
	errPhoneUnclear = errors.New("the connection to the hub broke before the answer came, so nobody knows whether it was done. Call look_at_phone before you do it again. install_app can be called again at once")
)

func (s *session) openCrew(request nodelink.AgentStart) *crew.Desk {
	if request.Crew == "" && !request.Pages && !request.Pictures && !request.Leaves || request.ApprovalPolicy == policyReadOnly {
		return nil
	}
	opened, err := crew.Open(crew.Offer{
		Role: request.Crew, Phones: request.Phones, Devices: request.Devices, Notifications: request.Notifications, Pages: request.Pages, Pictures: request.Pictures,
		Leaves: request.Leaves,
	}, s.askCrew)
	if err != nil {
		s.logger.Warn("an agent starts without the tools of tsynapse", "session", s.id, "error", err)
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

func (s *session) offerCrew(offer crew.Offer) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.crew == nil {
		return errNotRunning
	}
	s.crew.Offer(offer)
	return nil
}

func (s *session) askCrew(ctx context.Context, tool string, arguments any) (nodelink.AgentCrewAnswer, error) {
	switch wanted := arguments.(type) {
	case crew.PageAsk:
		return s.showPage(ctx, wanted)
	case crew.PictureAsk:
		return s.showPicture(ctx, wanted)
	case crew.FileToSend:
		return s.sendFile(ctx, wanted)
	default:
		return s.askHub(ctx, tool, arguments)
	}
}

func (s *session) askHub(ctx context.Context, tool string, arguments any) (nodelink.AgentCrewAnswer, error) {
	encoded, err := json.Marshal(arguments)
	if err != nil {
		return nodelink.AgentCrewAnswer{}, fmt.Errorf("read what the agent wants: %w", err)
	}
	asked := nodelink.AgentCrewAsk{SessionID: s.id, Run: s.run, Tool: tool, Arguments: encoded}
	answer, err := s.callCrew(ctx, asked)
	if err != nil || answer.Question == nil {
		return answer, err
	}
	approvalID, err := newApprovalID()
	if err != nil {
		return nodelink.AgentCrewAnswer{}, err
	}
	question := askingFor(approvalID, *answer.Question)
	decision := s.decide(ctx, question)
	if !decision.Allowed {
		return nodelink.AgentCrewAnswer{Text: denial(decision.Reason), Failed: true}, nil
	}
	asked.ApprovalID = s.yesFor(question)
	answer, err = s.callCrew(ctx, asked)
	if err == nil && answer.Question != nil {
		return nodelink.AgentCrewAnswer{}, errAskedInVain
	}
	return answer, err
}

func (s *session) callCrew(ctx context.Context, asked nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
	limit, ends := nodelink.LongestCrewCall, s.context
	if asked.Tool == nodelink.DeviceRun {
		turn, isStopping := s.currentTurn()
		if isStopping {
			return nodelink.AgentCrewAnswer{}, errTurnStopped
		}
		limit, ends = nodelink.LongestCommandCall, turn
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	defer context.AfterFunc(ends, cancel)()
	return s.hub.askCrew(ctx, asked)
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
	case nodelink.IsPhoneTool(asked.Tool) && errors.Is(err, nodelink.ErrDisconnected):
		return nodelink.AgentCrewAnswer{}, errPhoneUnclear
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
	running.letSuggest(request.Suggests)
	return nil, running.offerCrew(crew.Offer{Role: request.Role, Phones: request.Phones, Devices: request.Devices, Notifications: request.Notifications})
}

func (r run) claudeCrew() []string {
	if r.crew == nil {
		return nil
	}
	return []string{"--mcp-config", `{"mcpServers":{"` + crew.Name + `":{"type":"http","url":"` + r.crew.Address() +
		`","timeout":` + strconv.FormatInt(longestCrewTool.Milliseconds(), 10) + `,"headers":{"Authorization":"Bearer ${` + r.crew.Variable() + `}"}}}}`}
}

func (r run) codexCrew() []string {
	server := "mcp_servers." + crew.Name
	return []string{
		"--config", server + ".url=" + tomlText(r.crew.Address()),
		"--config", server + ".bearer_token_env_var=" + tomlText(r.crew.Variable()),
		"--config", fmt.Sprintf("%s.tool_timeout_sec=%d", server, int(longestCrewTool.Seconds())),
	}
}

func showsData(claudeTool string) bool {
	name, isOurs := strings.CutPrefix(claudeTool, claudeCrewTool)
	return isOurs && (nodelink.IsPhoneTool(name) || name == nodelink.DeviceNotifications)
}

func firstText(content json.RawMessage) string {
	var blocks []claudeBlock
	if json.Unmarshal(content, &blocks) != nil || len(blocks) == 0 {
		return claudeOutput(content)
	}
	return blocks[0].Text
}

func codexCrewOutput(result json.RawMessage) string {
	var told struct {
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(result, &told) != nil {
		return ""
	}
	return firstText(told.Content)
}
