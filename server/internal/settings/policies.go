package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/settings/store"
)

const (
	policiesAction  = "settings.agent_policies"
	summariesAction = "settings.sum_up_notifications"
	asDefault       = "default"
	longestName     = 64
	auditTimeout    = 5 * time.Second
)

var policies = []any{"ask", "read_only", "edit", "auto"}

type AgentPolicy string

func (AgentPolicy) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: policies}
}

type WantedPolicy string

func (WantedPolicy) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: append(slices.Clone(policies), asDefault)}
}

func namedPolicies(stored []byte) (map[string]AgentPolicy, error) {
	named := map[string]AgentPolicy{}
	if err := json.Unmarshal(stored, &named); err != nil {
		return nil, fmt.Errorf("read the approval policies of new agents: %w", err)
	}
	return named, nil
}

func plainPolicies(named map[string]AgentPolicy) map[string]string {
	plain := make(map[string]string, len(named))
	for name, policy := range named {
		plain[name] = string(policy)
	}
	return plain
}

func changeOf(wanted map[string]WantedPolicy) ([]byte, error) {
	if len(wanted) == 0 {
		return nil, nil
	}
	changed := make(map[string]*string, len(wanted))
	for name, policy := range wanted {
		if name == "" || len(name) > longestName || strings.ContainsRune(name, 0) {
			return nil, huma.Error422UnprocessableEntity("the name of an agent or a node is not valid")
		}
		chosen := string(policy)
		changed[name] = &chosen
		if chosen == asDefault {
			changed[name] = nil
		}
	}
	return json.Marshal(changed)
}

func readPolicies(row store.Setting) (byAgent, byNode map[string]AgentPolicy, err error) {
	byAgent, err = namedPolicies(row.AgentPolicies)
	if err != nil {
		return nil, nil, err
	}
	byNode, err = namedPolicies(row.AgentPolicyExceptions)
	return byAgent, byNode, err
}

func (s *Service) recordPolicies(ctx context.Context, wanted ...map[string]WantedPolicy) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditTimeout)
	defer cancel()
	for _, group := range wanted {
		for _, name := range slices.Sorted(maps.Keys(group)) {
			target := name + " " + string(group[name])
			if err := s.audit.Record(ctx, policiesAction, target, core.Succeeded); err != nil {
				s.logger.Error("record a changed approval policy", "error", err)
			}
		}
	}
}

func (s *Service) recordSummaries(ctx context.Context, wanted *bool) {
	if wanted == nil {
		return
	}
	target := "off"
	if *wanted {
		target = "on"
	}
	if err := s.audit.Record(ctx, summariesAction, target, core.Succeeded); err != nil {
		s.logger.Error("record a change of the summaries", "error", err)
	}
}
