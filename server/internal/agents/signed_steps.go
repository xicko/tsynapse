package agents

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	allowDangerousAction = "agent.allow_dangerous"

	needsFingerprint = "this step is dangerous, so allow it on your phone with your fingerprint"

	dangersLimit = 20
)

var (
	errNotDangerous  = huma.Error409Conflict("This request needs no fingerprint.")
	errCannotProtect = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "ask for a fingerprint before dangerous steps"))
)

type AskOwnerForStepInput struct {
	ApprovalPathInput
	Body struct {
		PublicKey []byte `json:"publicKey" maxLength:"400" doc:"The key of the owner on this phone, in the form that its keystore gives"`
	}
}

type AskStepGuardInput struct {
	NodeID string `path:"nodeId" maxLength:"100"`
	Body   struct {
		PublicKey []byte `json:"publicKey,omitempty" maxLength:"400" doc:"The key of the owner on this phone. Missing when it has none"`
	}
}

type AgentStepGuard struct {
	IsOn     bool   `json:"isOn" doc:"True when each dangerous step of an agent on this computer needs a fingerprint"`
	KnowsKey bool   `json:"knowsKey" doc:"True when the key of this phone counts there"`
	Program  string `json:"program" doc:"The program on the computer with which an administrator allows the key, or ends the protection"`
}

func (s *Service) registerSignedSteps(api huma.API) {
	huma.Register(api, core.Operation("ask-owner-for-dangerous-step", http.MethodPost, "/agent-approvals/{approvalId}/question", tag, "Ask the computer of a request what the owner has to sign to allow a dangerous step", http.StatusOK), s.askOwnerForStep)
	huma.Register(api, core.Operation("ask-agent-step-guard", http.MethodPost, "/agent-step-guards/{nodeId}/question", tag, "Ask a computer whether dangerous steps of its agents need a fingerprint", http.StatusOK), s.askStepGuard)
}

func dangersIn(told []string) []string {
	dangers := make([]string, 0, min(len(told), dangersLimit))
	for _, name := range told[:min(len(told), dangersLimit)] {
		dangers = append(dangers, shorten.Line(name, toolLimit))
	}
	return dangers
}

func needsSignature(asked store.AgentApproval, given answer) bool {
	return len(asked.Dangers) > 0 && given.allow && len(given.signature) == 0
}

func (s *Service) askOwnerForStep(ctx context.Context, input *AskOwnerForStepInput) (*core.Output[OwnerQuestion], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	approvalID, err := approvalIDFrom(&input.ApprovalPathInput)
	if err != nil {
		return nil, err
	}
	approval, err := s.findApproval(ctx, approvalID)
	switch {
	case err != nil:
		return nil, problem(err)
	case len(approval.Dangers) == 0:
		return nil, errNotDangerous
	case approval.Status != statusPending:
		return nil, problem(errDecided)
	}
	session, err := s.find(ctx, approval.SessionID)
	if err != nil {
		return nil, problem(err)
	}
	asked := nodelink.AgentStepAsk{
		SessionID: session.ID.String(), Run: session.Run, ApprovalID: approvalID.String(), PublicKey: input.Body.PublicKey, Language: wording.OfReader(ctx).Tag(),
	}
	var told nodelink.AgentOwnerAsked
	if err := s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentAskStep, asked, &told); err != nil {
		return nil, problem(whyNotSigned(err))
	}
	return &core.Output[OwnerQuestion]{Body: OwnerQuestion{Statement: told.Statement, Program: told.Program}}, nil
}

func (s *Service) handSignature(ctx context.Context, asked store.AgentApproval, given answer) error {
	if len(asked.Dangers) == 0 || !given.allow || asked.Status != statusPending {
		return nil
	}
	session, err := s.find(ctx, asked.SessionID)
	if err != nil {
		return err
	}
	return s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentSignStep, nodelink.AgentSignStep{
		SessionID: session.ID.String(), Run: session.Run, ApprovalID: asked.ID.String(), Signature: given.signature,
	}, nil)
}

func whyNotSigned(err error) error {
	switch {
	case nodelink.HasCode(err, nodelink.CodeNotFound):
		return errTooLate
	case errors.Is(err, nodelink.ErrDisconnected):
		return errNotAsking
	}
	return clientError(err)
}

func (s *Service) askStepGuard(ctx context.Context, input *AskStepGuardInput) (*core.Output[AgentStepGuard], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	if !s.isLinked(input.NodeID) {
		return nil, core.NodeError(nodelink.ErrDisconnected)
	}
	var told nodelink.AgentStepGuard
	err := s.call(ctx, sendTimeout, input.NodeID, nodelink.MethodAgentStepGuard, nodelink.AgentStepGuardAsk{PublicKey: input.Body.PublicKey}, &told)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errCannotProtect
	}
	if err != nil {
		return nil, clientError(err)
	}
	return &core.Output[AgentStepGuard]{Body: AgentStepGuard(told)}, nil
}
