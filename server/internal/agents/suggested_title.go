package agents

import (
	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const suggestedTitleLimit = 80

func wantsTitle(session store.AgentSession, role string) bool {
	return isReadByOwner(session, role) && !session.IsQuestion && session.SuggestedTitle == "" && session.TitleBy == "" && session.Title == usualTitle(session)
}

func (c *change) takeTitle(text string) {
	if text != "" && text == shorten.Line(text, suggestedTitleLimit) {
		c.session.SuggestedTitle = text
	}
}
