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

type MirrorBatchItem struct {
	_            struct{} `json:"-" additionalProperties:"true"`
	Sequence     int64    `json:"sequence" minimum:"1" doc:"Grows with every notification of the queue. Gaps are allowed"`
	Platform     string   `json:"platform" doc:"One of android, windows, macos and linux"`
	AppID        string   `json:"appId"`
	AppName      string   `json:"appName,omitempty"`
	Title        string   `json:"title,omitempty"`
	Body         string   `json:"body,omitempty"`
	Conversation string   `json:"conversation,omitempty"`
	PostedAt     string   `json:"postedAt" doc:"RFC 3339, by the clock of the device"`
	Distinct     bool     `json:"distinct,omitempty" doc:"True for one message of a conversation, where the same text twice is two messages"`
	Dismissed    bool     `json:"dismissed,omitempty" doc:"True when it was already removed on the device"`
}

type MirrorBatch struct {
	_         struct{}          `json:"-" additionalProperties:"true"`
	QueueID   string            `json:"queueId" format:"uuid" doc:"Names the queue that the sequences belong to. A device that starts counting again makes a new one"`
	SentAt    time.Time         `json:"sentAt" doc:"The time of this request, by the clock of the device"`
	Remaining int               `json:"remaining" minimum:"0" doc:"How many wait on the device after these"`
	Items     []MirrorBatchItem `json:"items" nullable:"false" maxItems:"100" doc:"Oldest first. A text that is too long is cut"`
}

type MirrorBatchInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     MirrorBatch
}

type MirrorBatchOutcome struct {
	Sequence       int64  `json:"sequence"`
	Outcome        string `json:"outcome" enum:"stored,duplicate,blocked,refused"`
	NotificationID string `json:"notificationId,omitempty"`
	Reason         string `json:"reason,omitempty" doc:"Why it was refused. Sending it again does not help"`
}

type MirrorBatchResult struct {
	LastSequence int64                `json:"lastSequence" doc:"Everything up to this one is settled, and the device can forget it"`
	Results      []MirrorBatchOutcome `json:"results" nullable:"false"`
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
	huma.Register(api, core.Operation("mirror-notification", http.MethodPost, "/devices/{deviceId}/notifications", tag, "Mirror a notification from the calling device", http.StatusOK), s.mirror)
	huma.Register(api, batchOperation(api), s.mirrorBatch)
	huma.Register(api, core.Operation("list-notifications", http.MethodGet, "/notifications", tag, "List mirrored notifications, the last shown first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("delete-notification", http.MethodDelete, "/notifications/{notificationId}", tag, "Delete a mirrored notification", http.StatusNoContent), s.delete)
	huma.Register(api, core.Operation("list-notification-rules", http.MethodGet, "/notification-rules", tag, "List the block rules", http.StatusOK), s.listRules)
	huma.Register(api, core.Operation("create-notification-rule", http.MethodPost, "/notification-rules", tag, "Block an app or a text", http.StatusCreated), s.createRule)
	huma.Register(api, core.Operation("delete-notification-rule", http.MethodDelete, "/notification-rules/{ruleId}", tag, "Delete a block rule", http.StatusNoContent), s.deleteRule)
}

func batchOperation(api huma.API) huma.Operation {
	operation := core.Operation("mirror-notifications", http.MethodPost, "/devices/{deviceId}/notifications/batch", tag, "Mirror up to 100 notifications from the calling device", http.StatusOK)
	operation.Description = "The body may be compressed with gzip. Sending the same batch again stores nothing twice."
	operation.BodyReadTimeout = batchReadTimeout
	operation.Middlewares = huma.Middlewares{unzipped(api)}
	return operation
}
