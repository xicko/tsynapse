package terminals

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	agentCategory = "agents"
	agentKey      = "terminal-agent:"
	agentCounts   = 12 * time.Hour
	mostAgents    = 100

	watchAction  = "terminal.watch_agents"
	watchTimeout = 15 * time.Second

	agentWaits  = "waits"
	agentDone   = "done"
	agentFailed = "failed"
	agentGoesOn = "goesOn"
)

var agentNames = map[string]string{"claude": "Claude Code", "codex": "Codex"}

type AgentStateInput struct {
	AgentID string `path:"agentId" format:"uuid" doc:"The id that the program itself gave its session"`
	Body    struct {
		Program string `json:"program" enum:"claude,codex"`
		State   string `json:"state" enum:"waits,done,failed,goesOn" doc:"goesOn takes back what was told before"`
		Title   string `json:"title,omitempty" maxLength:"200" doc:"What the program calls its session"`
		Project string `json:"project,omitempty" maxLength:"200" doc:"The name of its folder"`

		Tmux *TmuxChoice `json:"tmux,omitempty" doc:"The window of tmux in which it runs"`
	}
}

type agentsByHand struct {
	mutex sync.Mutex
	told  map[string]time.Time
}

type AgentWatch struct {
	Available  bool `json:"available" doc:"False when no agent that can tell of itself is installed there, or the computer is too old for it"`
	On         bool `json:"on"`
	Unreadable bool `json:"unreadable,omitempty" doc:"The settings of an agent hold a mistake, so nothing can be changed"`
	AsksFirst  bool `json:"asksFirst,omitempty" doc:"Codex tells only after its owner allowed it there. It asks at its next start"`

	Silent []string `json:"silent,omitempty" nullable:"false" enum:"claude,codex" doc:"The agents that are installed there and tell nothing yet"`
}

type AgentWatchInput struct {
	NodeID string `path:"nodeId" maxLength:"64"`
}

type ChangeAgentWatchInput struct {
	AgentWatchInput
	Body struct {
		On bool `json:"on"`
	}
}

func (s *Service) registerAgents(api huma.API) {
	huma.Register(api, core.Operation("get-agent-watch", http.MethodGet, "/agent-watches/{nodeId}", tag, "Say whether agents in ordinary terminals of a computer tell when they wait or are done", http.StatusOK), s.getAgentWatch)
	huma.Register(api, core.Operation("change-agent-watch", http.MethodPut, "/agent-watches/{nodeId}", tag, "Let the agents in ordinary terminals of a computer tell when they wait or are done. This changes the settings of the agents there", http.StatusOK), s.changeAgentWatch)
	huma.Register(api, core.Operation("tell-terminal-agent", http.MethodPut, "/terminal-agents/{agentId}", tag, "Tell every device that an agent in a terminal of the calling computer waits, is done or goes on", http.StatusNoContent), s.tellAgent)
}

func (s *Service) tellAgent(ctx context.Context, input *AgentStateInput) (*core.Empty, error) {
	caller, isKnown := identity.FromContext(ctx)
	if !isKnown {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	key := agentKey + caller.DeviceID + ":" + input.AgentID
	if input.Body.State == agentGoesOn {
		s.byHand.forget(key)
		s.dependencies.Push.Withdraw(key)
		return nil, nil
	}
	now := s.dependencies.Now()
	if !s.byHand.note(key, caller.DeviceID, now) {
		return nil, huma.Error429TooManyRequests("too many agents of this computer wait already")
	}
	message := messageOf(input, core.CallerName(ctx, s.dependencies.Devices, caller))
	message.Key, message.EndsAt = key, now.Add(agentCounts)
	message.Data["deviceId"] = caller.DeviceID
	return nil, s.dependencies.Push.Send(ctx, message)
}

func (s *Service) getAgentWatch(ctx context.Context, input *AgentWatchInput) (*core.Output[AgentWatch], error) {
	if _, err := ownerOf(ctx); err != nil {
		return nil, err
	}
	return s.askToWatch(ctx, input.NodeID, nodelink.TerminalWatch{})
}

func (s *Service) changeAgentWatch(ctx context.Context, input *ChangeAgentWatchInput) (*core.Output[AgentWatch], error) {
	if _, err := ownerOf(ctx); err != nil {
		return nil, err
	}
	changed, err := s.askToWatch(ctx, input.NodeID, nodelink.TerminalWatch{On: &input.Body.On})
	result := core.Succeeded
	if err != nil {
		result = core.Failed
	}
	s.record(ctx, watchAction, input.NodeID, result)
	return changed, err
}

func (s *Service) askToWatch(ctx context.Context, nodeID string, asked nodelink.TerminalWatch) (*core.Output[AgentWatch], error) {
	if !slices.Contains(s.dependencies.Nodes.WithCapability(toComputers.capability), nodeID) {
		return nil, errNoTerminals
	}
	ctx, cancel := context.WithTimeout(ctx, watchTimeout)
	defer cancel()
	var told nodelink.TerminalWatched
	err := s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodTerminalWatch, asked, &told)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.NodeError(err)
	}
	return &core.Output[AgentWatch]{Body: AgentWatch{Available: told.Available, On: told.On, Unreadable: told.Unreadable, AsksFirst: told.AsksFirst, Silent: knownAgents(told.Silent)}}, nil
}

func knownAgents(names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return agentNames[name] == "" })
}

func messageOf(input *AgentStateInput, computer string) core.Message {
	told, name := input.Body, agentNames[input.Body.Program]
	message := core.Message{Title: wording.AsIs(told.Title), Category: agentCategory, OnComputers: true, OnlyPushed: true, Data: map[string]string{}}
	switch told.State {
	case agentWaits:
		message.Body, message.Urgent = wording.Say("%s on %s waits for your answer", name, computer), true
	case agentFailed:
		message.Body = wording.Say("%s failed on %s", name, computer)
	default:
		message.Body = wording.Say("%s is done on %s", name, computer)
	}
	switch {
	case told.Title == "" && told.Project != "":
		message.Title = wording.AsIs(told.Project)
	case told.Title == "":
		message.Title = wording.AsIs(name)
	case told.Project != "":
		message.Body = wording.Say("%s, in %s", message.Body, told.Project)
	}
	if told.Tmux != nil {
		message.Data["tmux"] = told.Tmux.SessionID + "/" + told.Tmux.WindowID
	}
	return message
}

func (a *agentsByHand) note(key, deviceID string, now time.Time) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	ofDevice := 0
	for known, since := range a.told {
		if now.Sub(since) > agentCounts {
			delete(a.told, known)
		} else if known != key && strings.HasPrefix(known, agentKey+deviceID+":") {
			ofDevice++
		}
	}
	if ofDevice >= mostAgents {
		return false
	}
	if a.told == nil {
		a.told = map[string]time.Time{}
	}
	a.told[key] = now
	return true
}

func (a *agentsByHand) forget(key string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	delete(a.told, key)
}
