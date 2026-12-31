package hub

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

var asksThePhone = []string{
	"add-explorer-server", "answer-explorer-job", "ask-to-open-explorer-files", "change-explorer-server", "check-explorer-server",
	"expect-explorer-files", "make-explorer-folder", "rename-explorer-entry", "retry-explorer-job", "start-explorer-job", "undo-explorer-job",
	"change-agent-project", "change-agent-settings", "clone-agent-projects", "continue-agent-conversation", "create-folder", "create-job", "create-rule",
	"decide-agent-approval", "join-terminal", "make-agent-project", "open-terminal", "repair-agent-project-pull-request-by-itself", "request-file", "run-adb", "save-agent-instructions", "start-agent-sessions",
	"update-folder", "update-job", "update-rule", "update-settings",
}

var onlyFromThePhone = []string{
	"allow-github-changes", "allow-job", "allow-node", "allow-test-phone", "change-lookout", "decide-consent", "let-agent-skip-checks",
	"ask-agent-step-guard", "ask-owner-for-agent-without-checks", "ask-owner-for-dangerous-step", "turn-on-agent-approval-rule", "update-device-config",
}

var openToComputers = map[string][]string{
	"it says no, stops, ends or deletes": {
		"cancel-upload", "clear-agent-builds", "clear-file-arrivals", "close-agent-site", "close-screen", "close-terminal", "delete-agent-note", "delete-agent-session",
		"delete-bark", "delete-clip", "delete-clips", "delete-file", "delete-file-group", "delete-files", "delete-job", "delete-note", "delete-notification",
		"delete-notification-rule", "delete-notifications", "delete-push-token", "delete-rule", "delete-tag", "end-consent", "end-tmux-session", "forbid-test-phone",
		"forget-device-packages", "interrupt-agent-session", "let-agent-check-again", "lock-device-app", "merge-agent-project-pull-request-by-hand", "pause-all-agents",
		"remove-agent-approval-rule", "remove-agent-goal", "remove-agent-worktree", "remove-explorer-server", "remove-folder", "remove-node", "remove-notifications",
		"repair-agent-project-pull-request-by-hand", "stop-agent-loop", "stop-agent-session", "stop-all-agents", "stop-explorer-job", "stop-job-run", "stop-mock-location", "stop-ringing",
		"stop-running-program", "stop-simulated-phone", "take-back-agent-answer", "take-back-agent-message", "take-back-test-phone", "take-device-access", "unpin-clip",
		"withdraw-file-offer", "withdraw-node",
	},
	"a message to an agent, which keeps its policy": {
		"answer-agent-overload", "answer-agent-todo", "ask-agent-opinion", "edit-agent-message", "fork-agent-session", "resume-all-agents", "rewind-agent-session",
		"send-agent-message", "send-agent-message-now", "take-back-agent-session", "take-back-agent-turn", "upload-agent-attachment",
	},
	"it chooses among what the owner set up on that computer": {
		"begin-agent-mcp-login", "bring-back-agent-worktree", "change-agent-hand-over", "change-agent-watch", "choose-agent-mcp-servers",
		"choose-agent-skills", "end-agent-mcp-login", "follow-node",
		"remove-agent-allowance", "run-job", "set-agent-allowance", "set-agent-load-limit", "start-again", "tap-tag", "try-rule",
	},
	"the phone allowed GitHub changes of that computer before": {
		"comment-agent-project-pull-request", "merge-agent-project", "merge-agent-project-pull-request", "merge-agent-project-pull-request-when-ready",
		"push-unfinished-code",
	},
	"a phone allowed ADB on the computer that reaches the phone": {
		"act-on-device-app", "check-adb-cables", "connect-adb", "open-screen", "pair-adb", "prove-adb-cable", "send-device-input", "unlock-device",
	},
	"the phone chose tsynapse as its mock location app, and shows it with a button that stops it": {"change-mock-location", "start-mock-location"},
	"it only looks something up":                         {"check-folder", "find-map-route"},
	"the only phone may be the one that lost its access": {"give-device-access"},
	"it sends or shows something": {
		"answer-notification", "ask-wireless-debugging", "broadcast", "change-device-power", "create-note", "export-agent-session", "mirror-notification", "mirror-notifications",
		"offer-file", "open-agent-page", "open-agent-site", "open-page", "paste-terminal-picture", "pin-clip", "read-device-packages", "read-messages", "receive-text-message",
		"remove-agent-template", "renew-file-offer", "ring-device", "save-agent-artifact", "save-agent-template", "share-clip", "share-clip-picture", "tell-finished-command",
		"tell-terminal-agent", "test-push", "wake-device", "write-package-file",
	},
	"it uploads, reports or arranges": {
		"answer-device-app-lock", "append-upload", "change-agent-artifact", "change-agent-session", "change-agent-todo", "change-terminal", "check-agent-accounts",
		"choose-notification-summary-app", "create-backup", "create-notification-rule", "create-tag", "create-upload", "give-app-to-all", "introduce-upload", "keep-notification-kind",
		"leave-off", "note-received", "put-activity", "put-bark", "put-file-thumbnail", "put-push-token", "report-adb-port", "report-app-run",
		"report-battery", "report-delivery", "report-facts", "report-mock-location", "report-neighbours", "report-phone-state", "review-agent-artifacts", "see-agent-session",
		"settle-notification-answer", "settle-problem", "take-notification-answers", "update-backup-settings", "update-bark", "update-place",
		"update-presence", "update-problem-kind", "update-security-kind", "update-tag",
	},
}

func TestEveryChangeIsWeighedForThePhone(t *testing.T) {
	t.Parallel()
	document, err := Document()
	if err != nil {
		t.Fatal(err)
	}
	var described struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(document, &described); err != nil {
		t.Fatal(err)
	}
	left := slices.Concat(asksThePhone, onlyFromThePhone)
	for _, names := range openToComputers {
		left = append(left, names...)
	}
	for path, methods := range described.Paths {
		for method, body := range methods {
			if !slices.Contains([]string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}, strings.ToUpper(method)) {
				continue
			}
			var operation struct {
				ID string `json:"operationId"`
			}
			if err := json.Unmarshal(body, &operation); err != nil {
				t.Fatal(err)
			}
			index := slices.Index(left, operation.ID)
			if index < 0 {
				t.Errorf("%s %s is new. When a program on a computer gets more with it than it has there, ask the phone with Consents.Need. Then add %q to one list", method, path, operation.ID)
				continue
			}
			left = slices.Delete(left, index, index+1)
		}
	}
	if len(left) > 0 {
		t.Errorf("named twice, or gone: %v", left)
	}
}
