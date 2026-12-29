package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostRepeats  = 200
	repeatDetail = "allowed, because you said yes to exactly this command for the session"
)

var (
	claudeShells = []string{"Bash", "PowerShell"}
	unexecuted   = []string{"description"}
)

type asking struct {
	id      string
	tool    string
	summary string
	repeat  string

	kind      string
	questions []nodelink.AgentQuestion

	helper *nodelink.AgentHelperName

	command plainCommand
	shell   shellText
}

func repeatKey(tool, folder string, fields []field) string {
	parts := []string{tool, folder}
	hasCommand := false
	for _, field := range fields {
		if slices.Contains(unexecuted, field.name) {
			continue
		}
		hasCommand = hasCommand || (field.name == "command" && strings.TrimSpace(field.value) != "")
		parts = append(parts, field.name, field.value)
	}
	encoded, err := json.Marshal(parts)
	if err != nil || !hasCommand || folder == "" {
		return ""
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

func claudeAsking(request permissionRequest) asking {
	fields := fieldsOf(request.Input)
	asked := asking{tool: request.Tool, summary: summarize(fields), command: plainClaudeCommand(request, fields), shell: claudeShellText(request, fields)}
	if slices.Contains(claudeShells, request.Tool) {
		asked.repeat = repeatKey(request.Tool, request.Folder, fields)
	}
	return asked
}

func codexAsking(tool string, request codexRequest, fields, extras []field) asking {
	asked := asking{tool: tool, summary: summarize(slices.Concat(fields, extras))}
	if tool == codexCommand {
		asked.shell = shellText{line: request.Command, folder: request.Folder}
	}
	if tool == codexCommand && len(extras) == 0 {
		asked.repeat = repeatKey(tool, request.Folder, []field{{"command", request.Command}})
		asked.command = plainCommand{line: request.Command, folder: request.Folder}
	}
	return asked
}

func (s *session) mayRepeat(asked asking) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if asked.repeat == "" || !s.isRepeat(asked) || s.ending != "" || s.isHalting() {
		return false
	}
	s.add(nodelink.AgentEvent{Kind: "state", Tool: shorten.Bytes(visible(asked.tool), nameLimit), Detail: repeatDetail}, true)
	return true
}

func (s *session) isRepeat(asked asking) bool {
	_, isAllowed := s.repeats[asked.repeat]
	return isAllowed
}

func (s *session) yesFor(asked asking) string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if first := s.repeats[asked.repeat]; first != "" {
		return first
	}
	return asked.id
}

func askingFor(id string, question nodelink.AgentCrewQuestion) asking {
	asked := asking{id: id, tool: question.Title, summary: question.Text}
	if question.Repeatable {
		asked.repeat = repeatKey(question.Title, crew.Name, []field{{"command", question.Text}})
	}
	return asked
}

func (s *session) forgetRepeats() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.repeats = nil
}

func (s *session) allowRepeats(asked asking, decision nodelink.AgentDecision) {
	if !decision.Allowed || !decision.ForSession || asked.repeat == "" {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.repeats == nil {
		s.repeats = map[string]string{}
	}
	if len(s.repeats) < mostRepeats {
		s.repeats[asked.repeat] = asked.id
	}
}
