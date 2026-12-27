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
	if provider.name() != claudeName {
		return false
	}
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

func (c *claudeConversation) pauseSuggestions(paused bool, refused func()) {
	_ = c.ask(map[string]any{"subtype": "set_prompt_suggestions_paused", "paused": paused}, func(_ json.RawMessage, refusal error) {
		if refusal != nil {
			refused()
		}
	})
}

func (s *session) letSuggest(wanted bool) {
	s.mutex.Lock()
	talk, isClaude := s.conversation.(*claudeConversation)
	isNews := s.suggests && s.isQuiet == wanted
	s.isQuiet = !wanted
	s.mutex.Unlock()
	if isClaude && isNews {
		talk.pauseSuggestions(!wanted, s.leaveWhenQuiet)
	}
}

func (s *session) leaveWhenQuiet() {
	go func() {
		s.taking.Lock()
		defer s.taking.Unlock()
		s.mutex.Lock()
		isQuiet := s.isQuiet
		s.mutex.Unlock()
		if isQuiet {
			_ = s.leaveForChange(s.context)
		}
	}()
}

func (s *session) suggested(text string) {
	if !s.suggests {
		return
	}
	text = strings.Join(strings.Fields(strings.Map(withoutHidden, text)), " ")
	if text == "" || len(text) > suggestionLimit {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.isQuiet {
		s.leaveWhenQuiet()
		return
	}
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
