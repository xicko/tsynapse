package agent

import (
	"context"
	"encoding/json"
	"slices"
)

const (
	codexQuestion = "item/tool/requestUserInput"
	codexAsks     = "features.default_mode_request_user_input"
	secretReason  = "secrets are never typed into this app"
)

type codexReplies struct {
	Answers map[string]codexReplied `json:"answers"`
}

type codexReplied struct {
	Answers []string `json:"answers"`
}

func (c *codexConversation) inquires(message codexMessage) {
	if !c.run.asks {
		c.refuse(message.ID)
		return
	}
	inquiries, err := inquiriesIn(message.Params)
	if err != nil {
		c.run.report.problem("codex asked a question that cannot be shown")
		c.respond(message.ID, codexReplies{Answers: map[string]codexReplied{}})
		return
	}
	if slices.ContainsFunc(inquiries, func(inquiry inquiry) bool { return inquiry.Secret }) {
		c.run.report.problem("codex asked for a secret, which is always declined")
		c.respond(message.ID, sameReply(inquiries, "This question was not answered, because "+secretReason+"."))
		return
	}
	ctx, withdraw := context.WithCancel(context.Background())
	c.mutex.Lock()
	c.asked[string(message.ID)] = withdraw
	c.mutex.Unlock()
	go c.answers(ctx, withdraw, message.ID, inquiries)
}

func (c *codexConversation) answers(ctx context.Context, withdraw func(), id json.RawMessage, inquiries []inquiry) {
	defer withdraw()
	decision := c.run.decide(ctx, questionAsking(inquiries))
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.asked, string(id))
	if ctx.Err() != nil {
		return
	}
	replies := repliesTo(inquiries, decision)
	switch {
	case replies != nil:
		answered := codexReplies{Answers: make(map[string]codexReplied, len(inquiries))}
		for index, inquiry := range inquiries {
			answered.Answers[inquiry.ID] = codexReplied{Answers: replies[index]}
		}
		c.respond(id, answered)
	case decision.Expired && c.turnID != "":
		c.halting = true
		c.call("turn/interrupt", map[string]any{"threadId": c.threadID, "turnId": c.turnID}, func(json.RawMessage, error) {})
	default:
		c.respond(id, sameReply(inquiries, undecided(decision)))
	}
}

func sameReply(inquiries []inquiry, text string) codexReplies {
	replies := codexReplies{Answers: make(map[string]codexReplied, len(inquiries))}
	for _, inquiry := range inquiries {
		replies.Answers[inquiry.ID] = codexReplied{Answers: []string{text}}
	}
	return replies
}
