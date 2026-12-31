package agents

import (
	"context"
	"fmt"
	"net/http"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const onceMore = "asked once more"

func (s *Service) UseApprovers(approvers core.Approvers) {
	s.approvers = approvers
}

type notApproverError string

func (e notApproverError) Error() string {
	return string(e)
}

func (s *Service) checkApprover(ctx context.Context, caller identity.Caller, asked store.AgentApproval, given answer) error {
	session, err := s.find(ctx, asked.SessionID)
	if err != nil {
		return err
	}
	if given.reason != "" || given.allow && asked.Kind == kindQuestion {
		if err := s.mayWrite(ctx, caller, session); err != nil {
			return err
		}
	}
	if !given.allow || asked.Kind == kindQuestion {
		return nil
	}
	if asked.Kind == kindPlan && reachOf(session.ApprovalPolicy) <= reachOf(askPolicy) {
		return nil
	}
	refusal, err := s.approvers.WhyNotApprover(ctx, caller)
	if err != nil {
		return fmt.Errorf("find out who may approve: %w", err)
	}
	if refusal == "" && needsSignature(asked, given) {
		refusal = needsFingerprint
	}
	if refusal == "" {
		return nil
	}
	if asked.Status == statusPending {
		if allowed, _ := s.pushes.take(pushSource{nodeID: onceMore}, s.now()); allowed {
			s.deliverPush(ctx, session, waitingMessage(asked, stillAsks(asked, s.computerInWords(ctx, session.NodeID))))
		}
	}
	return notApproverError(refusal)
}

func needsPhone(refusal error) error {
	return core.Problem(http.StatusForbidden, core.NeedsPhone, refusal.Error())
}
