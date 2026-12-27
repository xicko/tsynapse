package agent

import (
	"encoding/json"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	unreadableKind = "unreadable"
	untypedKind    = "untyped"

	comparedRelease = "release"

	claudeRequestKind = "control_request/"
	codexItemKind     = "item/"

	unknownKindsAtMost = 10
)

var (
	knownClaudeMessages = []string{
		"active_goal", "assistant", "auth_status", "command_lifecycle", "control_cancel_request", "control_request", "control_response", "conversation_reset",
		"keep_alive", "prompt_suggestion", "rate_limit_event", "result", "stream_event", "tool_progress", "tool_use_summary", "user",
		"system/api_retry", "system/background_tasks_changed", "system/code_change_published", "system/commands_changed",
		"system/compact_boundary", "system/control_request_progress", "system/dev_intent", "system/elicitation_complete", "system/files_persisted",
		"system/hook_progress", "system/hook_response", "system/hook_started", "system/informational", "system/init",
		"system/local_command_output", "system/memory_recall", "system/mirror_error", "system/model_refusal_fallback",
		"system/model_refusal_no_fallback", "system/notification", "system/peer_message_hold", "system/per_turn_effort_changed",
		"system/permission_check_status", "system/permission_denied", "system/plugin_install", "system/session_state_changed",
		"system/session_title_changed", "system/session_writes_lost", "system/status", "system/task_notification", "system/task_progress",
		"system/task_started", "system/task_updated", "system/thinking_tokens", "system/vcs_state_changed", "system/worker_shutting_down",
	}
	knownClaudeRequests = []string{claudeMayUse, "elicitation", "hook_callback", "mcp_message", "request_user_dialog"}

	knownCodexMessages = []string{
		"account/gatewayOAuth/changed", "account/login/completed", "account/rateLimits/updated", "account/updated", "app/list/updated",
		"autoApprovalReview/strictReviewRequired", "command/exec/outputDelta", "configWarning", "deprecationNotice", "error",
		"externalAgentConfig/import/completed", "externalAgentConfig/import/progress", "fs/changed", "fuzzyFileSearch/sessionCompleted",
		"fuzzyFileSearch/sessionUpdated", "guardianWarning", "hook/completed", "hook/started", "item/agentMessage/delta",
		"item/autoApprovalReview/completed", "item/autoApprovalReview/started", "item/commandExecution/outputDelta",
		"item/commandExecution/terminalInteraction", "item/completed", "item/fileChange/outputDelta", "item/fileChange/patchUpdated",
		"item/mcpToolCall/progress", "item/plan/delta", "item/reasoning/summaryPartAdded", "item/reasoning/summaryTextDelta",
		"item/reasoning/textDelta", "item/started", "mcpServer/event/stream/notification", "mcpServer/oauthLogin/completed",
		"mcpServer/startupStatus/updated", "model/rerouted", "model/safetyBuffering/updated", "model/verification",
		"modelProvider/authRecoveryCompleted", "modelProvider/authRecoveryStarted", "process/exited", "process/outputDelta", "project/changed",
		"rawResponse/completed", "rawResponseItem/completed", "remoteControl/status/changed", "serverRequest/resolved", "skills/changed",
		"thread/archived", "thread/attachment/updated", "thread/closed", "thread/compacted", "thread/deleted", "thread/environment/connected",
		"thread/environment/disconnected", "thread/goal/cleared", "thread/goal/updated", "thread/name/updated", "thread/prediction/updated",
		"thread/project/updated", "thread/queue/changed", "thread/readState/changed", "thread/realtime/closed", "thread/realtime/error",
		"thread/realtime/item/completed", "thread/realtime/item/started", "thread/realtime/item/transcript/delta", "thread/realtime/itemAdded",
		"thread/realtime/outputAudio/delta", "thread/realtime/sdp", "thread/realtime/started", "thread/realtime/transcript/delta",
		"thread/realtime/transcript/done", "thread/reverted", "thread/sample/textDelta", "thread/search/partial", "thread/section/changed",
		"thread/settings/updated", "thread/started", "thread/status/changed", "thread/tokenUsage/updated", "thread/unarchived", "turn/completed",
		"turn/diff/updated", "turn/moderationMetadata", "turn/plan/updated", "turn/started", "warning", "windows/worldWritableWarning",
		"windowsSandbox/setupCompleted",
	}
	knownCodexRequests = []string{
		"account/chatgptAuthTokens/refresh", "applyPatchApproval", "attestation/generate", "execCommandApproval", "item/commandExecution/requestApproval",
		"item/fileChange/requestApproval", "item/permissions/requestApproval", "item/tool/call", codexQuestion, "mcpServer/elicitation/request",
	}
	knownCodexItems = []string{
		"agentMessage", "collabAgentToolCall", "commandExecution", "contextCompaction", "dynamicToolCall", "enteredReviewMode", "exitedReviewMode",
		"fileChange", "functionCallOutput", "hookPrompt", "imageGeneration", "imageView", "mcpToolCall", "plan", "reasoning", "sleep",
		"subAgentActivity", "userMessage", "webSearch",
	}
)

func knownKinds(isNewRelease bool) []nodelink.AgentKnown {
	known := []nodelink.AgentKnown{
		{Provider: claudeName, Kinds: slices.Concat(knownClaudeMessages, prefixed(claudeRequestKind, knownClaudeRequests))},
		{Provider: codexName, Kinds: slices.Concat(knownCodexMessages, knownCodexRequests, prefixed(codexItemKind, knownCodexItems))},
	}
	if isNewRelease {
		known[0].Settled = []string{unreadableKind, untypedKind, claudeRequestKind + untypedKind}
		known[1].Settled = []string{unreadableKind, untypedKind, codexItemKind + untypedKind}
	}
	return known
}

func (e *Executor) isNewRelease() bool {
	compared, err := e.state.ReadFile(comparedRelease)
	return err != nil || string(compared) != version.Current()
}

func (e *Executor) rememberRelease() {
	if err := e.state.WriteFile(comparedRelease, []byte(version.Current()), 0o600); err != nil {
		e.logger.Warn("the version that the hub knows is not kept", "error", withoutPath(err))
	}
}

func prefixed(prefix string, names []string) []string {
	kinds := make([]string, len(names))
	for index, name := range names {
		kinds[index] = prefix + name
	}
	return kinds
}

type unknownKinds struct {
	version string
	met     []string
	counts  map[string]int64
}

func (u *unknownKinds) take() *nodelink.AgentUnknown {
	if len(u.counts) == 0 {
		return nil
	}
	told := &nodelink.AgentUnknown{Version: u.version}
	for _, name := range u.met {
		if count := u.counts[name]; count > 0 {
			told.Kinds = append(told.Kinds, nodelink.AgentUnknownKind{Name: name, Count: count})
		}
	}
	u.counts = nil
	return told
}

func (s *session) madeBy(program string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.unknown.version = versionPattern.FindString(program)
}

func (s *session) meets(known []string, kind, prefix string) {
	if slices.Contains(known, kind) {
		return
	}
	if kind == "" {
		kind = untypedKind
	}
	kind = shorten.Bytes(visible(prefix+kind), nameLimit)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	isNew := !slices.Contains(s.unknown.met, kind)
	if isNew && len(s.unknown.met) == unknownKindsAtMost {
		return
	}
	if s.unknown.counts == nil {
		s.unknown.counts = map[string]int64{}
	}
	s.unknown.counts[kind]++
	if isNew {
		s.unknown.met = append(s.unknown.met, kind)
		s.logger.Warn("an agent sent a kind of message that this version does not know", "session", s.id, "program", s.unknown.version, "kind", kind)
		s.add(nodelink.AgentEvent{Kind: "state", Unknown: s.unknown.take()}, true)
	}
}

func cannotRead(report reporter, line []byte) {
	if json.Valid(line) {
		report.meets(nil, unreadableKind, "")
	}
}
