package agents

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	overloadAction = "agent.overload"

	overloadSwitch = "switch"
	overloadAgain  = "again"
	overloadWait   = "wait"

	overloadPrompt  = "The model was overloaded, so your turn broke off. The owner did not stop you. Look at what is already done and go on."
	overloadNote    = "Continued after the model was overloaded"
	overloadedAsked = "its model is overloaded, and the owner is asked whether it may continue with another one"
)

var errNotOverloaded = errors.New("the model is no longer overloaded, or this was already answered")

type AgentOverload struct {
	Model string `json:"model,omitempty" doc:"The model that is overloaded. Missing when the agent did not name it"`
	Tries bool   `json:"tries,omitempty" doc:"True while the agent still tries to reach the model and continues by itself when that works. Otherwise its turn has ended"`
}

type AnswerOverloadInput struct {
	PathInput
	Body struct {
		Answer string `json:"answer" enum:"switch,again,wait" doc:"switch: continue with another model, in this session only. again: try the same model once more now. wait: change nothing and ask no more"`
		Model  string `json:"model,omitempty" minLength:"1" maxLength:"100" doc:"The model to continue with. Needed for switch"`
	}
}

func overloadOf(row store.AgentSession) *AgentOverload {
	if !row.IsOverloaded {
		return nil
	}
	return &AgentOverload{Model: row.OverloadedModel, Tries: isActive(row.State)}
}

func (c *change) heedOverload(event nodelink.AgentEvent) {
	if event.State == "" {
		return
	}
	mayAsk := c.session.OpinionOf == nil && c.session.ResumeToken != "" && c.session.Continues == ""
	if !event.Overloaded || !mayAsk {
		c.forgetOverload()
		return
	}
	c.overloads = true
	c.session.IsOverloaded, c.session.OverloadedModel = true, cmp.Or(c.session.RunningModel, c.session.Model)
}

func (c *change) forgetOverload() {
	c.settledOverload = c.settledOverload || c.session.IsOverloaded
	c.session.IsOverloaded, c.session.OverloadedModel = false, ""
}

func (c *change) switchedFrom(before store.AgentSession) {
	if c.session.Model == before.Model {
		return
	}
	c.session.SwitchedFrom = cmp.Or(before.SwitchedFrom, before.Model, before.OverloadedModel)
	if c.session.SwitchedFrom == c.session.Model {
		c.session.SwitchedFrom = ""
	}
}

func (s *Service) announceOverload(ctx context.Context, made *change) (isAsked bool) {
	key := "overload:" + made.session.ID.String()
	if made.settledOverload {
		s.push.Withdraw(key)
	}
	if !made.overloads || !made.session.IsOverloaded {
		return false
	}
	s.sendPush(ctx, made.session, func(computer wording.Text) core.Message {
		return core.Message{
			Body:       wording.Say("The model is overloaded on %s. Continue with another one?", computer),
			Key:        key,
			Urgent:     true,
			OnlyPushed: true,
			Data:       map[string]string{"sessionId": made.session.ID.String()},
		}
	})
	return true
}

func (s *Service) answerOverload(ctx context.Context, input *AnswerOverloadInput) (*core.Output[AgentSession], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	model := strings.TrimSpace(storable(input.Body.Model))
	if (input.Body.Answer == overloadSwitch) != (model != "") {
		return nil, huma.Error422UnprocessableEntity("a model belongs to the answer switch, and only to that")
	}
	session, err := s.settleOverload(ctx, caller, sessionID, input.Body.Answer, model)
	s.recordOutcome(ctx, overloadAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return s.answerWith(ctx, session)
}

func (s *Service) settleOverload(ctx context.Context, caller identity.Caller, sessionID uuid.UUID, answer, model string) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return session, err
	}
	if !session.IsOverloaded {
		return session, errNotOverloaded
	}
	if err := s.mayWrite(ctx, caller, session); err != nil {
		return session, err
	}
	ctx = context.WithoutCancel(ctx)
	wanted, _ := settingsOf(session).with(settings{model: model})
	switch {
	case answer == overloadWait:
		return s.change(ctx, sessionID, func(_ context.Context, made *change) error {
			made.forgetOverload()
			return nil
		})
	case !s.isLinked(session.NodeID):
		return session, nodelink.ErrDisconnected
	case isActive(session.State):
		return s.beginAgain(ctx, session, wanted)
	default:
		return s.continueAfterOverload(ctx, caller, session, wanted)
	}
}

func (s *Service) beginAgain(ctx context.Context, session store.AgentSession, wanted settings) (store.AgentSession, error) {
	adjusted, err := s.adjustOn(ctx, session, wanted, overloadPrompt)
	switch {
	case nodelink.HasCode(err, nodelink.CodeNotFound), nodelink.HasCode(err, nodelink.CodeTurnOver):
		return session, errNotOverloaded
	case nodelink.HasCode(err, nodelink.CodeUnavailable):
		return session, errOnlyAtRest
	case err != nil:
		return session, err
	}
	return s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		made.adjustThrough(cmp.Or(adjusted.Event, programEnded), wanted)
		made.switchedFrom(session)
		made.forgetOverload()
		return nil
	})
}

func (s *Service) continueAfterOverload(ctx context.Context, caller identity.Caller, session store.AgentSession, wanted settings) (store.AgentSession, error) {
	switched, err := s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		made.adjustTo(wanted)
		made.switchedFrom(session)
		return nil
	})
	if err != nil {
		return session, err
	}
	if err := s.pass(ctx, switched, request{text: overloadPrompt, because: overloadNote, renews: true}); err != nil {
		return session, err
	}
	if err := s.noteAsker(ctx, session.ID, caller); err != nil {
		return session, err
	}
	return s.find(ctx, session.ID)
}
