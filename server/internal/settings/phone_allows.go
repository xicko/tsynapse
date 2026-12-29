package settings

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const policiesConsent = "settings.agent_policies"

func (s *Service) needPhoneForPolicies(ctx context.Context, byAgent, byNode map[string]WantedPolicy) error {
	if len(byAgent) == 0 && len(byNode) == 0 {
		return nil
	}
	current, err := s.Current(ctx)
	if err != nil {
		return err
	}
	widest := core.PolicyReadOnly
	var wider []string
	widens := func(name, from, to string) {
		if core.ReachOf(to) <= core.ReachOf(from) {
			return
		}
		wider = append(wider, name)
		if core.ReachOf(to) > core.ReachOf(widest) {
			widest = to
		}
	}
	afterwards := maps.Clone(current.AgentPolicies)
	for _, name := range slices.Sorted(maps.Keys(byAgent)) {
		to := usual(byAgent[name], core.PolicyAsk)
		widens(name, orAsk(current.AgentPolicies[name]), to)
		afterwards[name] = to
	}
	least, most := core.PolicyAsk, core.PolicyAsk
	for _, policy := range afterwards {
		if core.ReachOf(policy) < core.ReachOf(least) {
			least = policy
		}
		if core.ReachOf(policy) > core.ReachOf(most) {
			most = policy
		}
	}
	for _, name := range slices.Sorted(maps.Keys(byNode)) {
		from, hasOwn := current.AgentPolicyExceptions[name]
		if !hasOwn {
			from = least
		}
		if byNode[name] == asDefault && !hasOwn {
			continue
		}
		widens(core.NameOf(ctx, s.devices, name), from, usual(byNode[name], most))
	}
	if len(wider) == 0 {
		return nil
	}
	return s.consents.Need(ctx, core.Consent{
		Kind: policiesConsent, Subject: []any{byAgent, byNode},
		Says: wording.Say("Let new agents do more, up to: %s. This counts for %s", core.WhatItDoes(widest), strings.Join(wider, ", ")),
	})
}

func usual(wanted WantedPolicy, standard string) string {
	if wanted == asDefault {
		return standard
	}
	return string(wanted)
}

func orAsk(policy string) string {
	if policy == "" {
		return core.PolicyAsk
	}
	return policy
}
