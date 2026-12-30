package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	askPolicy  = core.PolicyAsk
	autoPolicy = core.PolicyAuto

	computerHasNoAuto = "computer"
	unknownPolicy     = "the approval policy is not known"
	againInAuto       = "runs on its own again, with the safety check of the agent"
)

var policiesByReach = core.PoliciesByReach

var (
	errNoAuto = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "work in Auto"))

	whyNotAuto = map[string]string{
		nodelink.AgentModelHasNoAuto:   "%s, because this model has no Auto",
		nodelink.AgentProgramHasNoAuto: "%s, because the agent on this computer needs an update for Auto",
		nodelink.AgentRefusesAuto:      "%s, because the agent offers no Auto here at the moment",
		nodelink.AgentGuardsSteps:      "%s, because this computer asks for a fingerprint before dangerous steps",
		computerHasNoAuto:              "%s, because tsynapse on this computer needs an update for Auto",
	}
)

func reachOf(policy string) int {
	return core.ReachOf(policy)
}

func narrower(own, most string) string {
	if most == sameAsSession {
		most = own
	}
	return policiesByReach[min(reachOf(own), reachOf(most))]
}

func (s *Service) policiesFor(ctx context.Context, order order) []string {
	policies := make([]string, len(order.targets))
	var settings core.SettingsValues
	if order.policy == "" {
		var err error
		if settings, err = s.settings.Current(ctx); err != nil {
			s.logger.Error("read what a new agent may do", "error", err)
		}
	}
	for index, target := range order.targets {
		policies[index] = cmp.Or(order.policy, settings.AgentPolicy(target.Provider, target.NodeID), askPolicy)
		if target.Question && order.policy == "" {
			policies[index] = narrower(askPolicy, policies[index])
		}
	}
	return policies
}

func isUnknownPolicy(err error) bool {
	var refused *nodelink.Error
	return errors.As(err, &refused) && refused.Code == nodelink.CodeInvalid && refused.Message == unknownPolicy
}

func (s *Service) startOn(ctx context.Context, timeout time.Duration, session store.AgentSession, asked request, start nodelink.AgentStart) (started nodelink.AgentStarted, isOlder bool, err error) {
	err = s.callCarrying(ctx, timeout, session.NodeID, nodelink.MethodAgentStart, asked, start, &started)
	if start.ApprovalPolicy != autoPolicy || !isUnknownPolicy(err) {
		return started, false, err
	}
	start.ApprovalPolicy = askPolicy
	err = s.callCarrying(ctx, timeout, session.NodeID, nodelink.MethodAgentStart, asked, start, &started)
	return started, true, err
}

func (s *Service) adjustOn(ctx context.Context, session store.AgentSession, changed settings, again string) (nodelink.AgentAdjusted, error) {
	var adjusted nodelink.AgentAdjusted
	wanted := nodelink.AgentAdjust{
		SessionID: session.ID.String(), Run: session.Run, Model: changed.model, Effort: changed.effort, ApprovalPolicy: changed.policy, Again: again,
	}
	err := s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentAdjust, wanted, &adjusted)
	if changed.policy != autoPolicy || !isUnknownPolicy(err) {
		return adjusted, err
	}
	if session.ApprovalPolicy != autoPolicy {
		return adjusted, errNoAuto
	}
	wanted.ApprovalPolicy = askPolicy
	return adjusted, s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentAdjust, wanted, &adjusted)
}

func (c *change) meantBy(told settings) settings {
	if told.policy == askPolicy && c.session.ApprovalPolicy == autoPolicy && c.session.WithoutAuto == computerHasNoAuto {
		told.policy = autoPolicy
	}
	return told
}

func (c *change) takeActing(told *nodelink.AgentActing, at time.Time) {
	if told == nil || policyWords[told.Policy] == "" {
		return
	}
	because := told.Because
	if whyNotAuto[because] == "" {
		because = nodelink.AgentRefusesAuto
	}
	c.actsAs(told.Policy, because, at)
}

func (c *change) actsAs(policy, because string, at time.Time) {
	detail := againInAuto
	if policy == autoPolicy {
		policy, because = "", ""
	} else {
		detail = fmt.Sprintf(whyNotAuto[because], policyWords[policy])
	}
	if c.session.RunningPolicy == policy && c.session.WithoutAuto == because {
		return
	}
	c.session.RunningPolicy, c.session.WithoutAuto = policy, because
	c.add(store.CreateAgentEventsParams{Kind: kindState, Body: c.session.State, Detail: detail, At: at})
}

func (s *AgentSession) actsAs(row store.AgentSession) {
	if row.ApprovalPolicy == autoPolicy {
		s.RunningPolicy, s.WithoutAuto = row.RunningPolicy, row.WithoutAuto
	}
}
