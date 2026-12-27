package push

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

var everyone = target{}

type keptMessage struct {
	core.Message

	Title string      `json:"title"`
	Body  string      `json:"body"`
	Texts spokenTexts `json:"texts"`
}

type leftMessage struct {
	target
	message
	reason error
}

func (s *Service) keep(ctx context.Context, left []leftMessage) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.pace.storePatience)
	defer cancel()
	for _, one := range left {
		if err := s.keepOne(ctx, one); err != nil {
			logDropped(s.dependencies.Logger, one.target, one.message, err)
			continue
		}
		logMessage(s.dependencies.Logger, "kept a push message for the next start", one.target, one.message, one.reason)
	}
}

func (s *Service) keepOne(ctx context.Context, one leftMessage) error {
	id, err := uuid.Parse(one.id)
	if err != nil {
		return fmt.Errorf("name a push message: %w", err)
	}
	content, err := json.Marshal(keptMessage{
		Message: one.Message, Title: one.Title.String(), Body: one.Body.String(), Texts: spokenTexts{Title: one.Title, Body: one.Body},
	})
	if err != nil {
		return fmt.Errorf("write a push message: %w", err)
	}
	kept := store.KeepPushMessageParams{ID: id, Provider: one.provider, DeviceID: one.deviceID, Content: content, ExpiresAt: one.ExpiresAt}
	if err := s.queries.KeepPushMessage(ctx, kept); err != nil {
		return fmt.Errorf("keep a push message: %w", err)
	}
	return nil
}

func (s *Service) goOn(ctx context.Context, courier *courier) {
	ctx, cancel := context.WithTimeout(ctx, s.pace.storePatience)
	defer cancel()
	kept, err := s.queries.TakeKeptPushMessages(ctx)
	if err != nil {
		s.dependencies.Logger.Error("read the push messages from before the restart", "error", err)
		return
	}
	for _, row := range kept {
		to := target{provider: row.Provider, deviceID: row.DeviceID}
		waiting := message{id: row.ID.String()}
		var content keptMessage
		if err := json.Unmarshal(row.Content, &content); err != nil {
			s.dependencies.Logger.Error("read a push message from before the restart", "message", row.ID, "error", err)
			continue
		}
		waiting.Message = content.Message
		waiting.Title, waiting.Body = content.Texts.Title, content.Texts.Body
		if content.Texts == (spokenTexts{}) {
			waiting.Title, waiting.Body = wording.AsIs(content.Title), wording.AsIs(content.Body)
		}
		switch {
		case to == everyone:
			s.putBack(waiting)
		case courier.serves(to.provider):
			courier.enqueue(to, waiting)
		}
	}
}

func (c *courier) serves(provider string) bool {
	return slices.Contains(c.providers(), provider) || (provider == providerNtfy && c.ntfy != nil)
}
