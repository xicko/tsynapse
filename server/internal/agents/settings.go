package agents

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	settingsAction = "agent.settings"
	onlyAtRest     = "agents:only-at-rest"

	modelLimit  = 100
	effortLimit = 40

	programEnded = math.MaxInt64
)

var (
	errCannotAdjust = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "change a running session"))
	errOnlyAtRest   = core.Problem(http.StatusConflict, onlyAtRest, "The agent takes this change only while it is idle. Stop its turn, or wait until it is done.")

	errStillPlans = huma.Error409Conflict("The agent changes nothing until you approve its plan. It can only become read-only after that.")

	policyWords = map[string]string{"ask": "asks first", "edit": "changes files on its own", "read_only": "only reads", "auto": "runs on its own, with the safety check of the agent"}
)

type AgentRoom struct {
	Used int64 `json:"used" doc:"The tokens that the conversation takes"`
	Size int64 `json:"size" doc:"The tokens that fit"`
}

type ChangeAgentSettingsInput struct {
	PathInput
	Body struct {
		Model          string `json:"model,omitempty" minLength:"1" maxLength:"100"`
		Effort         string `json:"effort,omitempty" pattern:"^[a-z][a-z0-9_-]{0,39}$" doc:"One of the efforts that the agent offers"`
		ApprovalPolicy string `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit,auto"`
	}
}

type settings struct {
	model  string
	effort string
	policy string
}

func settingsOf(session store.AgentSession) settings {
	return settings{model: session.Model, effort: session.Effort, policy: session.ApprovalPolicy}
}

func toldSettings(told *nodelink.AgentSettings) (settings, bool) {
	if told == nil || policyWords[told.ApprovalPolicy] == "" || len(told.Model) > modelLimit || len(told.Effort) > effortLimit {
		return settings{}, false
	}
	return settings{model: storable(told.Model), effort: storable(told.Effort), policy: told.ApprovalPolicy}, true
}

func (s settings) with(wanted settings) (changed settings, words []string) {
	changed = s
	if wanted.model != "" && wanted.model != s.model {
		changed.model = wanted.model
		words = append(words, wanted.model)
	}
	if wanted.effort != "" && wanted.effort != s.effort {
		changed.effort = wanted.effort
		words = append(words, fmt.Sprintf("%s effort", wanted.effort))
	}
	if wanted.policy != "" && wanted.policy != s.policy {
		changed.policy = wanted.policy
		words = append(words, policyWords[wanted.policy])
	}
	return changed, words
}

func (s *Service) changeSettings(ctx context.Context, input *ChangeAgentSettingsInput) (*core.Output[AgentSession], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	if err := s.needPhoneToLoosen(ctx, sessionID, input.Body.ApprovalPolicy); err != nil {
		return nil, problem(err)
	}
	session, err := s.adjust(ctx, sessionID, settings{model: storable(input.Body.Model), effort: input.Body.Effort, policy: input.Body.ApprovalPolicy})
	s.recordOutcome(ctx, settingsAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return s.answerWith(ctx, session)
}

func (s *Service) adjust(ctx context.Context, sessionID uuid.UUID, wanted settings) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	changed, words := settingsOf(session).with(wanted)
	if len(words) == 0 {
		return session, nil
	}
	if !isActive(session.State) && session.ResumeToken == "" {
		return store.AgentSession{}, errCannotContinue
	}
	if session.Plan == planWanted && changed.policy == readOnlyPolicy {
		return store.AgentSession{}, errStillPlans
	}
	ctx = context.WithoutCancel(ctx)
	adjusted, err := s.adjustOn(ctx, session, changed, "")
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return store.AgentSession{}, errCannotAdjust
	case nodelink.HasCode(err, nodelink.CodeUnavailable):
		return store.AgentSession{}, errOnlyAtRest
	}
	if reachOf(changed.policy) > reachOf(session.ApprovalPolicy) {
		s.noteStart(ctx, session)
	}
	if err != nil && !nodelink.HasCode(err, nodelink.CodeNotFound) {
		return store.AgentSession{}, err
	}
	return s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		made.adjustThrough(cmp.Or(adjusted.Event, programEnded), changed)
		return nil
	})
}

func (c *change) adjustThrough(event int64, told settings) {
	if event < c.session.SettingsEvent {
		return
	}
	c.session.SettingsEvent = event
	c.adjustTo(told)
}

func (c *change) adjustTo(told settings) {
	changed, words := settingsOf(c.session).with(told)
	if len(words) == 0 {
		return
	}
	c.forgetRunning(changed)
	if changed.model != c.session.Model {
		c.session.SwitchedFrom = ""
	}
	c.session.Model, c.session.Effort, c.session.ApprovalPolicy = changed.model, changed.effort, changed.policy
	c.add(store.CreateAgentEventsParams{
		Kind: kindState, Body: c.session.State, Detail: shorten.Line(fmt.Sprintf("changed to %s", strings.Join(words, ", ")), detailLimit), At: c.now,
	})
}

func (c *change) forgetRunning(changed settings) {
	if changed.model != c.session.Model {
		c.session.RunningModel, c.session.RunningEffort = "", ""
	}
	if changed.effort != c.session.Effort {
		c.session.RunningEffort = ""
	}
}

func (c *change) takeRunning(running *nodelink.AgentRunning) {
	if running != nil && running.Model != "" && len(running.Model) <= modelLimit && len(running.Effort) <= effortLimit {
		c.session.RunningModel, c.session.RunningEffort = storable(running.Model), storable(running.Effort)
	}
}

func (c *change) takeRoom(room *nodelink.AgentRoom) {
	if room != nil && room.Used >= 0 && room.Size > 0 {
		c.session.RoomUsed, c.session.RoomSize = min(room.Used, room.Size), room.Size
	}
}

func roomOf(row store.AgentSession) *AgentRoom {
	if row.RoomSize == 0 {
		return nil
	}
	return &AgentRoom{Used: row.RoomUsed, Size: row.RoomSize}
}

func (s *Service) registerSteering(api huma.API) {
	huma.Register(api, core.Operation("change-agent-settings", http.MethodPatch, "/agent-sessions/{sessionId}/settings", tag, "Change the model, the effort or the approval policy of an agent session", http.StatusOK), s.changeSettings)
	huma.Register(api, core.Operation("answer-agent-overload", http.MethodPost, "/agent-sessions/{sessionId}/overload", tag, "Answer whether an agent continues with another model while its own is overloaded", http.StatusOK), s.answerOverload)
	huma.Register(api, core.Operation("list-agent-commands", http.MethodGet, "/agent-sessions/{sessionId}/commands", tag, "List the commands and skills that the agent offers in the folder of a session", http.StatusOK), s.listCommands)
	huma.Register(api, core.Operation("find-agent-files", http.MethodGet, "/agent-sessions/{sessionId}/files", tag, "Find files by name in the folder of a session, without what Git ignores", http.StatusOK), s.findFiles)
	huma.Register(api, core.Operation("list-agent-place-commands", http.MethodGet, "/agent-commands", tag, "List the commands and skills that an agent offers in a folder of a node, for the first prompt of a session", http.StatusOK), s.listPlaceCommands)
	huma.Register(api, core.Operation("find-agent-place-files", http.MethodGet, "/agent-files", tag, "Find files by name in a folder of a node, without what Git ignores, for the first prompt of a session", http.StatusOK), s.findPlaceFiles)
}
