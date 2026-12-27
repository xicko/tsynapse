package agent

import (
	"maps"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	helperTextLimit   = 16 << 10
	helperOutputLimit = 2 << 10
	mostHelpers       = 1000

	launchedHelper = "The helper works in the background."
)

func (s step) limit() int {
	if s.helper != "" || s.starts.ID != "" {
		return helperOutputLimit
	}
	return outputLimit
}

func (s *session) helper(id string, told nodelink.AgentHelper, text, reason string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.noteHelper(id, told.State == nodelink.HelperWorking)
	s.addAboutHelper(id, told, text, reason)
}

func (s *session) helperSays(id, text string) {
	if !s.box.isCrowded() {
		s.add(nodelink.AgentEvent{Kind: nodelink.AgentHelperKind, HelperID: id, Text: shorten.Counted(text, helperTextLimit)}, false)
	}
}

func (s *session) addAboutHelper(id string, told nodelink.AgentHelper, text, reason string) {
	told.Task = shorten.Counted(told.Task, helperTextLimit)
	s.add(nodelink.AgentEvent{
		Kind: nodelink.AgentHelperKind, HelperID: id, Helper: &told, Text: shorten.Counted(text, helperTextLimit), Detail: shorten.Counted(reason, reasonLimit),
	}, true)
}

func (s *session) noteHelper(id string, works bool) {
	if !works {
		delete(s.helpers, id)
		return
	}
	if s.helpers == nil {
		s.helpers = map[string]bool{}
	}
	s.helpers[id] = true
}

func (s *session) leavesOut(used step) bool {
	return used.helper != "" && used.starts.ID == "" && s.box.isCrowded()
}

func (s *session) tellOfLostHelpers() {
	reason := s.reason
	if reason == "" {
		reason = endedReason
	}
	for _, id := range slices.Sorted(maps.Keys(s.helpers)) {
		s.addAboutHelper(id, nodelink.AgentHelper{State: nodelink.HelperStopped}, "", reason)
	}
	s.helpers = nil
}

func (o *outbox) isCrowded() bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return len(o.pending) >= outboxEvents/2 || o.bytes >= outboxBytes/2
}
