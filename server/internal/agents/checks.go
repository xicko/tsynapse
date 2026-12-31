package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	skipChecksAction = "agent.without_checks"
	checkAgainAction = "agent.checks_again"

	checksAgain = "goes by its approval policy again, because the program of the agent ended"
)

var (
	errNotRunningNow = huma.Error409Conflict("The agent does not run now. Send it a message first.")
	errCannotSkip    = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "let an agent do everything without asking"))
	errMaySkipChecks = huma.Error502BadGateway("The computer did not confirm it. The agent may do everything without asking now. If you are not sure, let it ask again.")
	errStillNoChecks = huma.Error502BadGateway("The computer did not confirm it, so the agent may still do everything without asking. Try it again, or stop its session.")
	errOwnComputer   = huma.Error403Forbidden("a computer cannot allow this for itself, use another device")
	errNotYourAgent  = huma.Error403Forbidden("this agent may do everything without asking now, so only the phone of the person who allowed it can write to it. Let it ask again first")
	errSomebodyElse  = huma.Error403Forbidden("only the person who gave the agent its task can allow this")
)

type AgentWithoutChecks struct {
	Since time.Time `json:"since"`
}

type AskOwnerInput struct {
	PathInput
	Body struct {
		PublicKey []byte `json:"publicKey" maxLength:"400" doc:"The key of the owner on this phone, in the form that its keystore gives"`
	}
}

type OwnerQuestion struct {
	Statement *ownerkey.Statement `json:"statement,omitempty" doc:"What the phone shows and signs. Missing while the computer does not allow this key"`
	Program   string              `json:"program,omitempty" doc:"The program on the computer with which an administrator allows the key. Missing when the key is allowed"`
}

type SkipChecksInput struct {
	PathInput
	Body struct {
		Signature []byte `json:"signature" maxLength:"400" doc:"The statement, signed with the key of the owner"`
	}
}

func (s *Service) registerChecks(api huma.API) {
	const path = "/agent-sessions/{sessionId}/without-checks"
	huma.Register(api, core.Operation("ask-owner-for-agent-without-checks", http.MethodPost, path+"/question", tag, "Ask the computer of a session what the owner has to sign, so that the agent works without checks", http.StatusOK), s.askOwner)
	huma.Register(api, core.Operation("let-agent-skip-checks", http.MethodPost, path, tag, "Let the agent of a session work without checks until its program ends", http.StatusOK), s.letSkipChecks)
	huma.Register(api, core.Operation("let-agent-check-again", http.MethodDelete, path, tag, "Turn the checks of a session on again", http.StatusOK), s.letCheckAgain)
}

func (s *Service) askOwner(ctx context.Context, input *AskOwnerInput) (*core.Output[OwnerQuestion], error) {
	session, err := s.sessionToSkip(ctx, &input.PathInput)
	if err != nil {
		return nil, err
	}
	asked := nodelink.AgentOwnerAsk{SessionID: session.ID.String(), Run: session.Run, PublicKey: input.Body.PublicKey, Language: wording.OfReader(ctx).Tag()}
	var told nodelink.AgentOwnerAsked
	if err := s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentAskOwner, asked, &told); err != nil {
		return nil, whyNoChange(err)
	}
	return &core.Output[OwnerQuestion]{Body: OwnerQuestion{Statement: told.Statement, Program: told.Program}}, nil
}

func (s *Service) letSkipChecks(ctx context.Context, input *SkipChecksInput) (*core.Output[AgentSession], error) {
	session, err := s.sessionToSkip(ctx, &input.PathInput)
	if err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)
	session, err = s.skipChecks(ctx, session, input.Body.Signature)
	s.recordOutcome(ctx, skipChecksAction, session.ID, err)
	if err != nil && !errors.Is(err, errMaySkipChecks) {
		return nil, problem(whyNoChange(err))
	}
	s.pushChecks(ctx, session, wording.Say("%s on %s may do everything without asking now, allowed from %s", nameOf(session.Provider), s.computerInWords(ctx, session.NodeID), s.nameOfCaller(ctx)))
	if err != nil {
		return nil, problem(whyNoChange(err))
	}
	return s.answerWith(ctx, session)
}

func (s *Service) letCheckAgain(ctx context.Context, input *PathInput) (*core.Output[AgentSession], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)
	session, err := s.checkAgain(ctx, sessionID)
	s.recordOutcome(ctx, checkAgainAction, sessionID, err)
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWith(ctx, session)
}

func (s *Service) nameOfCaller(ctx context.Context) string {
	caller, _ := identity.FromContext(ctx)
	return core.CallerName(ctx, s.devices, caller)
}

func (s *Service) sessionToSkip(ctx context.Context, input *PathInput) (store.AgentSession, error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return store.AgentSession{}, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return store.AgentSession{}, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, problem(err)
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("find out who may let an agent work without checks: %w", err)
	}
	refused := error(nil)
	switch {
	case refusal != "":
		refused = huma.Error403Forbidden(refusal)
	case caller.DeviceID == session.NodeID:
		refused = errOwnComputer
	case session.AskedLogin != caller.Login:
		refused = errSomebodyElse
	}
	if refused != nil {
		s.record(ctx, skipChecksAction, session.ID.String(), core.Refused)
		return store.AgentSession{}, refused
	}
	switch {
	case !isActive(session.State):
		return store.AgentSession{}, errNotRunningNow
	case !s.isLinked(session.NodeID):
		return store.AgentSession{}, core.NodeError(nodelink.ErrDisconnected)
	}
	return session, nil
}

func (s *Service) mayWrite(ctx context.Context, caller identity.Caller, session store.AgentSession) error {
	if !skipsChecks(session) {
		return nil
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return fmt.Errorf("find out who may write to an agent without checks: %w", err)
	}
	if refusal != "" || caller.DeviceID == session.NodeID || caller.Login != session.AskedLogin {
		return errNotYourAgent
	}
	return nil
}

func (s *Service) skipChecks(ctx context.Context, session store.AgentSession, signature []byte) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, session.ID)
	if err != nil {
		return session, err
	}
	defer release()
	begun, err := s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		if made.session.Run != session.Run || !isActive(made.session.State) {
			return errNotRunningNow
		}
		made.session.WithoutChecksSince = cmp.Or(made.session.WithoutChecksSince, &made.now)
		return nil
	})
	if err != nil {
		return session, err
	}
	var changed nodelink.AgentChecksChanged
	wanted := nodelink.AgentSkipChecks{SessionID: session.ID.String(), Run: session.Run, Signature: signature}
	err = s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentSkipChecks, wanted, &changed)
	if err != nil && !isRefusal(err) {
		s.logger.Error("a computer did not confirm that a session works without checks", "session", session.ID, "error", err)
		return begun, errMaySkipChecks
	}
	if err != nil {
		return session, errors.Join(err, s.keepChecks(ctx, begun))
	}
	return s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		if changed.Event <= made.session.ChecksEvent {
			return nil
		}
		made.session.ChecksEvent = changed.Event
		made.session.WithoutChecksSince = cmp.Or(made.session.WithoutChecksSince, &made.now)
		return nil
	})
}

func (s *Service) keepChecks(ctx context.Context, begun store.AgentSession) error {
	_, err := s.change(ctx, begun.ID, func(_ context.Context, made *change) error {
		if made.session.Run == begun.Run && made.session.ChecksEvent == begun.ChecksEvent {
			made.session.WithoutChecksSince = nil
		}
		return nil
	})
	return err
}

func (s *Service) checkAgain(ctx context.Context, sessionID uuid.UUID) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return store.AgentSession{}, err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil || session.WithoutChecksSince == nil {
		return session, err
	}
	var changed nodelink.AgentChecksChanged
	err = s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentCheckAgain, nodelink.AgentCheckAgain{SessionID: sessionID.String(), Run: session.Run}, &changed)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeNotFound) {
		s.logger.Error("a computer did not confirm that a session has its checks again", "session", sessionID, "error", err)
		return session, errStillNoChecks
	}
	return s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		if made.session.Run != session.Run {
			return nil
		}
		if changed.Event == 0 {
			made.loseWithoutChecks()
			return nil
		}
		made.session.ChecksEvent = max(made.session.ChecksEvent, changed.Event)
		made.session.WithoutChecksSince = nil
		return nil
	})
}

func (c *change) heedChecks(event nodelink.AgentEvent) {
	if event.ChecksAgain && event.Number > c.session.ChecksEvent {
		c.session.ChecksEvent, c.session.WithoutChecksSince = event.Number, nil
	}
}

func (c *change) loseWithoutChecks() {
	if c.session.WithoutChecksSince != nil {
		c.session.WithoutChecksSince = nil
		c.record(c.session.State, "", checksAgain)
	}
}

func isRefusal(err error) bool {
	var refused *nodelink.Error
	return errors.As(err, &refused)
}

func whyNoChange(err error) error {
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return errCannotSkip
	case nodelink.HasCode(err, nodelink.CodeNotFound):
		return errNotRunningNow
	}
	return clientError(err)
}

func (s *Service) pushChecks(ctx context.Context, session store.AgentSession, body wording.Text) {
	caller, _ := identity.FromContext(ctx)
	ctx, cancel := context.WithTimeout(ctx, finishTimeout)
	defer cancel()
	err := s.push.Send(ctx, core.Message{
		Title: wording.AsIs(shorten.Line(s.pushTitle(ctx, session), pushLimit)), Body: body, Category: core.CategoryAgents,
		Key: "checks:" + session.ID.String(), Urgent: true, OnlyPushed: true, ExcludeDeviceID: caller.DeviceID,
		Data: map[string]string{"sessionId": session.ID.String()},
	})
	if err != nil {
		s.logger.Error("the other devices were not told that a session works without checks", "session", session.ID, "error", err)
	}
}

func skipsChecks(session store.AgentSession) bool {
	return session.WithoutChecksSince != nil && isActive(session.State)
}

func withoutChecksOf(session store.AgentSession) *AgentWithoutChecks {
	if !skipsChecks(session) {
		return nil
	}
	return &AgentWithoutChecks{Since: *session.WithoutChecksSince}
}
