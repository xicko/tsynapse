package agent

import (
	"context"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const blockedWithoutReason = "it gave no reason"

func (e *Executor) withoutAuto(ctx context.Context, provider provider, program, policy string) string {
	if policy != policyAuto || provider.name() != claudeName {
		return ""
	}
	version, err := e.versions.of(ctx, program)
	if err != nil {
		return nodelink.AgentRefusesAuto
	}
	known, err := e.modelsOf(ctx, provider, program, version)
	switch {
	case err != nil:
		return nodelink.AgentRefusesAuto
	case !known.auto:
		return nodelink.AgentProgramHasNoAuto
	}
	return ""
}

func (s *session) acts(policy, because string) {
	acting := nodelink.AgentActing{Policy: policy, Because: because}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending != "" || s.acting == acting {
		return
	}
	s.acting = acting
	s.add(nodelink.AgentEvent{Kind: "state", Acting: &acting}, true)
}

func (s *session) stoppedBy(agent, reason string) {
	reason = strings.Join(strings.Fields(visible(reason)), " ")
	if reason == "" {
		reason = blockedWithoutReason
	}
	s.add(nodelink.AgentEvent{Kind: "state", Detail: "stopped by " + agent + ": " + clippedLine(reason)}, false)
}

func clippedLine(text string) string {
	if shown := cut(text, reasonLimit); shown != text {
		return shown + "…"
	}
	return text
}
