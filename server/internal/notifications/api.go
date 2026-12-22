package notifications

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "notifications"

type NotificationContent struct {
	Platform     string    `json:"platform" enum:"android,windows,macos,linux"`
	AppID        string    `json:"appId" minLength:"1" maxLength:"255"`
	AppName      string    `json:"appName,omitempty" maxLength:"255"`
	Title        string    `json:"title,omitempty" maxLength:"1000"`
	Body         string    `json:"body,omitempty" maxLength:"10000"`
	Conversation string    `json:"conversation,omitempty" maxLength:"1000"`
	PostedAt     time.Time `json:"postedAt"`
}

type Notification struct {
	NotificationContent
	ID       string `json:"id" format:"uuid"`
	DeviceID string `json:"deviceId"`
	IconURL  string `json:"iconUrl,omitempty" format:"uri"`
}

type MirrorInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     NotificationContent
}

type MirrorResult struct {
	Outcome        string `json:"outcome" enum:"stored,duplicate,blocked"`
	NotificationID string `json:"notificationId,omitempty"`
}

type ListInput struct {
	core.PageInput
	DeviceIDs []string  `query:"deviceId,explode" maxItems:"50"`
	Platform  string    `query:"platform" enum:"android,windows,macos,linux"`
	AppID     string    `query:"appId" maxLength:"255"`
	Search    string    `query:"search" maxLength:"200"`
	Since     time.Time `query:"since"`
	Until     time.Time `query:"until"`
}

type PathInput struct {
	NotificationID string `path:"notificationId" format:"uuid"`
}

type NotificationRule struct {
	ID        string    `json:"id" format:"uuid"`
	Kind      string    `json:"kind" enum:"app,text"`
	Pattern   string    `json:"pattern"`
	DeviceID  string    `json:"deviceId,omitempty" doc:"Absent when the rule covers every device"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateNotificationRuleInput struct {
	Body struct {
		Kind     string `json:"kind" enum:"app,text"`
		Pattern  string `json:"pattern" minLength:"1" maxLength:"200"`
		DeviceID string `json:"deviceId,omitempty" maxLength:"64"`
	}
}

type RulePathInput struct {
	RuleID string `path:"ruleId" format:"uuid"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("mirror-notification", http.MethodPost, "/devices/{deviceId}/notifications", tag, "Mirror a notification from the calling device", http.StatusOK), core.NotImplemented[MirrorInput, core.Output[MirrorResult]])
	huma.Register(api, core.Operation("list-notifications", http.MethodGet, "/notifications", tag, "List mirrored notifications, newest first", http.StatusOK), core.NotImplemented[ListInput, core.Output[core.Page[Notification]]])
	huma.Register(api, core.Operation("delete-notification", http.MethodDelete, "/notifications/{notificationId}", tag, "Delete a mirrored notification", http.StatusNoContent), core.NotImplemented[PathInput, core.Empty])
	huma.Register(api, core.Operation("list-notification-rules", http.MethodGet, "/notification-rules", tag, "List the block rules", http.StatusOK), core.NotImplemented[core.PageInput, core.Output[core.Page[NotificationRule]]])
	huma.Register(api, core.Operation("create-notification-rule", http.MethodPost, "/notification-rules", tag, "Block an app or a text", http.StatusCreated), core.NotImplemented[CreateNotificationRuleInput, core.Created[NotificationRule]])
	huma.Register(api, core.Operation("delete-notification-rule", http.MethodDelete, "/notification-rules/{ruleId}", tag, "Delete a block rule", http.StatusNoContent), core.NotImplemented[RulePathInput, core.Empty])
}
