package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const (
	mentionSign  = "@"
	harmlessSign = "＠"
)

var (
	claudeAside = []string{
		"--print", "--verbose",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--model", "haiku",
		"--effort", "low",
		"--tools", "",
		"--disallowedTools", "mcp__*",
		"--strict-mcp-config",
		"--setting-sources", "",
		"--settings", `{"disableAllHooks":true,"disableArtifact":true}`,
		"--disable-slash-commands",
		"--no-session-persistence",
	}
	claudeAsideVariables = []string{
		"CLAUDE_CODE_DISABLE_ATTACHMENTS=1",
		"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1",
		"CLAUDE_CODE_DISABLE_AUTO_MEMORY=1",
		"CLAUDE_CODE_DISABLE_ARTIFACT=1",
		"CLAUDE_CODE_DISABLE_CRON=1",
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
		"ENABLE_CLAUDEAI_MCP_SERVERS=false",
	}
)

func (claude) answer(ctx context.Context, wanted aside) (answer string, err error) {
	begun := visit{
		program: wanted.program, folder: wanted.folder, patience: asidePatience, variables: claudeAsideVariables,
		arguments: append(append([]string{}, claudeAside...), "--system-prompt", wanted.instructions),
	}
	err = begun.make(ctx, func(asked probe) error {
		text := strings.ReplaceAll(wanted.text, mentionSign, harmlessSign)
		said := claudeInput{Type: "user", UUID: uuid.NewString(), Message: claudeMessage{Role: "user", Content: text}}
		if err := asked.write.Encode(said); err != nil {
			return fmt.Errorf("ask claude: %w", err)
		}
		answer, err = asked.claudeAnswer()
		return err
	})
	return answer, err
}

func (p probe) claudeAnswer() (string, error) {
	isBare := false
	for p.lines.Scan() {
		var told struct {
			Type    string            `json:"type"`
			Subtype string            `json:"subtype"`
			Tools   []json.RawMessage `json:"tools"`
			IsError bool              `json:"is_error"`
			Result  string            `json:"result"`
		}
		if json.Unmarshal(p.lines.Bytes(), &told) != nil {
			continue
		}
		switch {
		case told.Type == "system" && told.Subtype == "init":
			if told.Tools == nil || len(told.Tools) > 0 {
				return "", errHasTools
			}
			isBare = true
		case told.Type == "result" && !isBare:
			return "", errHasTools
		case told.Type == "result" && (told.IsError || told.Subtype != "success"):
			return "", errUnanswered
		case told.Type == "result":
			return told.Result, nil
		}
	}
	return "", errUnanswered
}
