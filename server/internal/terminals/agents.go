package terminals

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	agentCategory = "agents"
	agentKey      = "terminal-agent:"
	agentCounts   = 24 * time.Hour
	mostAgents    = 100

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

func (s *Service) registerAgents(api huma.API) {
	huma.Register(api, core.Operation("tell-terminal-agent", http.MethodPut, "/terminal-agents/{agentId}", tag, "Tell every device that an agent in a terminal of the calling computer waits, is done or goes on", http.StatusNoContent), s.tellAgent)
}

func (s *Service) tellAgent(ctx context.Context, input *AgentStateInput) (*core.Empty, error) {
	caller, isKnown := identity.FromContext(ctx)
	if !isKnown {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	key := agentKey + caller.DeviceID + ":" + input.AgentID
	if input.Body.State == agentGoesOn {
		if s.byHand.forget(key) {
			s.dependencies.Push.Withdraw(key)
		}
		return nil, nil
	}
	now := s.dependencies.Now()
	if !s.byHand.note(key, caller.DeviceID, now) {
		return nil, huma.Error429TooManyRequests("too many agents of this computer wait already")
	}
	message := messageOf(input, core.CallerName(ctx, s.dependencies.Devices, caller))
	message.Key, message.EndsAt = key, now.Add(agentCounts)
	message.Data["nodeId"] = caller.DeviceID
	return nil, s.dependencies.Push.Send(ctx, message)
}

func messageOf(input *AgentStateInput, computer string) core.Message {
	told, name := input.Body, agentNames[input.Body.Program]
	message := core.Message{Title: told.Title, Category: agentCategory, OnComputers: true, OnlyPushed: true, Data: map[string]string{}}
	switch told.State {
	case agentWaits:
		message.Body, message.Urgent = name+" on "+computer+" waits for your answer", true
	case agentFailed:
		message.Body = name + " failed on " + computer
	default:
		message.Body = name + " is done on " + computer
	}
	switch {
	case message.Title == "" && told.Project != "":
		message.Title = told.Project
	case message.Title == "":
		message.Title = name
	case told.Project != "":
		message.Body += ", in " + told.Project
	}
	if told.Tmux != nil {
		message.Data["tmuxSessionId"], message.Data["tmuxWindowId"] = told.Tmux.SessionID, told.Tmux.WindowID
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

func (a *agentsByHand) forget(key string) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	_, isKnown := a.told[key]
	delete(a.told, key)
	return isKnown
}
