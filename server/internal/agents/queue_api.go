package agents

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	whenAfterTurn = "after_turn"
	editAction    = "agent.message.edit"
)

type EditMessageInput struct {
	WaitingMessageInput
	Body struct {
		Revision    int64    `json:"revision" minimum:"1" doc:"As it was read. When the message has another one by now, the answer is 409 and nothing changes"`
		Text        *string  `json:"text,omitempty" maxLength:"100000" doc:"The new text, which also replaces the attachments. Empty only together with attachments"`
		Attachments []string `json:"attachments,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The ids of all pictures and files that go with the new text"`
		Editing     bool     `json:"editing,omitempty" doc:"Without a text: true keeps the message back for two minutes, because somebody edits it, and false lets it go again"`
	}
}

func (s *Service) registerQueue(api huma.API) {
	huma.Register(api, core.Operation("edit-agent-message", http.MethodPatch, "/agent-sessions/{sessionId}/messages/{messageId}", tag, "Change a message that waits for the end of the turn", http.StatusOK), s.changeMessage)
	huma.Register(api, core.Operation("send-agent-message-now", http.MethodPost, "/agent-sessions/{sessionId}/messages/{messageId}/send", tag, "Send a message now that waits for the end of the turn", http.StatusAccepted), s.sendMessageNow)
}

func (i *WaitingMessageInput) ids() (sessionID, messageID uuid.UUID, err error) {
	if sessionID, err = sessionIDFrom(&i.PathInput); err != nil {
		return sessionID, messageID, err
	}
	if messageID, err = uuid.Parse(i.MessageID); err != nil {
		return sessionID, messageID, problem(errUnknownMessage)
	}
	return sessionID, messageID, nil
}

func (s *Service) changeMessage(ctx context.Context, input *EditMessageInput) (*core.Output[WaitingMessage], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, messageID, err := input.ids()
	if err != nil {
		return nil, err
	}
	wanted := edit{revision: input.Body.Revision, isEditing: input.Body.Editing}
	if wanted.attachments, err = core.ParseIDs("body.attachments", input.Body.Attachments); err != nil {
		return nil, err
	}
	if input.Body.Text != nil {
		text := storable(*input.Body.Text)
		if strings.TrimSpace(text) == "" && len(wanted.attachments) == 0 {
			return nil, blank("body.text")
		}
		wanted.text = &text
	}
	message, err := s.editMessage(ctx, caller, sessionID, messageID, wanted)
	if wanted.text != nil {
		s.recordOutcome(ctx, editAction, sessionID, err)
		s.noteUse(ctx, sessionID, err)
	}
	if err != nil {
		return nil, problem(err)
	}
	known, err := s.describe(ctx, message.Attachments)
	if err != nil {
		return nil, err
	}
	return &core.Output[WaitingMessage]{Body: known.message(message)}, nil
}

func (s *Service) sendMessageNow(ctx context.Context, input *WaitingMessageInput) (*core.Output[SentMessage], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, messageID, err := input.ids()
	if err != nil {
		return nil, err
	}
	queued, err := s.sendNow(ctx, sessionID, messageID)
	s.recordOutcome(ctx, messageAction, sessionID, err)
	s.noteUse(ctx, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return &core.Output[SentMessage]{Body: SentMessage{Queued: queued}}, nil
}
