package push

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "push"

type PushTokenInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Provider string `path:"provider" enum:"fcm"`
	Body     struct {
		Token string `json:"token" minLength:"1" maxLength:"4096" writeOnly:"true"`
	}
}

type DeletePushTokenInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Provider string `path:"provider" enum:"fcm"`
}

type BroadcastInput struct {
	Body struct {
		Title  string `json:"title" minLength:"1" maxLength:"200"`
		Body   string `json:"body" minLength:"1" maxLength:"2000"`
		Urgent bool   `json:"urgent,omitempty"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("put-push-token", http.MethodPut, "/devices/{deviceId}/push-tokens/{provider}", tag, "Store the calling device push token", http.StatusNoContent), core.NotImplemented[PushTokenInput, core.Empty])
	huma.Register(api, core.Operation("delete-push-token", http.MethodDelete, "/devices/{deviceId}/push-tokens/{provider}", tag, "Forget the calling device push token", http.StatusNoContent), core.NotImplemented[DeletePushTokenInput, core.Empty])
	huma.Register(api, core.Operation("broadcast", http.MethodPost, "/broadcasts", tag, "Send a push message to every device", http.StatusAccepted), core.NotImplemented[BroadcastInput, core.Empty])
}
