package agent

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeSuggests  = "--prompt-suggestions"
	suggestionLimit = 300
)

func (e *Executor) suggests(ctx context.Context, provider provider, program string) bool {
	known, err := e.offeredWithin(ctx, modelsPatience, provider, program)
	return err == nil && known.suggests
}

func (r run) claudeSuggestions() []string {
	if !r.suggests {
		return nil
	}
	return []string{claudeSuggests, "true"}
}

func (c *claudeConversation) suggested(line []byte) {
	var told struct {
		Suggestion string `json:"suggestion"`
	}
	if json.Unmarshal(line, &told) == nil {
		c.report.suggested(told.Suggestion)
	}
}

func (s *session) suggested(text string) {
	text = strings.Join(strings.Fields(strings.Map(withoutHidden, text)), " ")
	if text == "" || len(text) > suggestionLimit {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending == "" && s.state == stateIdle {
		s.add(nodelink.AgentEvent{Kind: "state", SuggestedMessage: text}, true)
	}
}

func withoutHidden(character rune) rune {
	if isHidden(character) {
		return -1
	}
	return character
}
