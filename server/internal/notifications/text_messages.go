package notifications

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	outcomeNoCode = "no_code"

	platformIPhone  = "ios"
	messagesOfApple = "com.apple.MobileSMS"
)

type TextMessageInput struct {
	Body struct {
		_    struct{} `json:"-" additionalProperties:"true"`
		Text string   `json:"text" minLength:"1" maxLength:"10000" doc:"The text of the message"`
	}
}

type TextMessageResult struct {
	Outcome        string `json:"outcome" enum:"stored,duplicate,blocked,no_code" doc:"The hub keeps only a message with a one-time code"`
	NotificationID string `json:"notificationId,omitempty" format:"uuid"`
}

func (s *Service) registerTextMessages(api huma.API) {
	operation := core.Operation("receive-text-message", http.MethodPost, "/text-messages", tag, "Pass on the one-time code of a text message that the calling device received", http.StatusOK)
	operation.Description = "For the automation of an iPhone, where no app may read messages. A message without a one-time code is neither stored nor passed on."
	huma.Register(api, operation, s.receiveTextMessage)
}

func (s *Service) receiveTextMessage(ctx context.Context, input *TextMessageInput) (*core.Output[TextMessageResult], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	if loginCodeIn("", input.Body.Text) == "" {
		return &core.Output[TextMessageResult]{Body: TextMessageResult{Outcome: outcomeNoCode}}, nil
	}
	accepted, err := s.accept(ctx, caller, NotificationContent{
		Platform: platformIPhone, AppID: messagesOfApple, AppName: "Messages", Body: input.Body.Text, PostedAt: s.now(),
	})
	if err != nil {
		return nil, err
	}
	return &core.Output[TextMessageResult]{Body: TextMessageResult(accepted)}, nil
}
