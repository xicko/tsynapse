package agent

import (
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const blockedWithoutReason = "it gave no reason"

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
	s.add(nodelink.AgentEvent{Kind: "state", Detail: fmt.Sprintf("stopped by %s: %s", agent, clippedLine(reason))}, false)
}

func clippedLine(text string) string {
	if shown := shorten.Bytes(text, reasonLimit); shown != text {
		return shown + "…"
	}
	return text
}
