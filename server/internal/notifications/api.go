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
	Platform     string    `json:"platform" enum:"android,windows,macos,linux,ios"`
	AppID        string    `json:"appId" minLength:"1" maxLength:"255"`
	AppName      string    `json:"appName,omitempty" maxLength:"255"`
	Title        string    `json:"title,omitempty" maxLength:"1000"`
	Body         string    `json:"body,omitempty" maxLength:"10000"`
	Conversation string    `json:"conversation,omitempty" maxLength:"1000"`
	ChannelID    string    `json:"channelId,omitempty" maxLength:"255" doc:"What Android calls the channel of its app, such as weather_daily. Other systems have none"`
	ChannelName  string    `json:"channelName,omitempty" maxLength:"255" doc:"The name of the channel as the settings of Android show it"`
	PostedAt     time.Time `json:"postedAt"`
}

type NotificationCopy struct {
	ID          string     `json:"id" format:"uuid"`
	DeviceID    string     `json:"deviceId"`
	AppID       string     `json:"appId"`
	DismissedAt *time.Time `json:"dismissedAt,omitempty" doc:"When it was opened or removed on that device"`
	Silent      bool       `json:"silent,omitempty" doc:"True when it made no sound on that device"`
	NotificationOffer
}

type Notification struct {
	NotificationContent
	ID       string `json:"id" format:"uuid"`
	DeviceID string `json:"deviceId"`
	IconURL  string `json:"iconUrl,omitempty" format:"uri"`

	DismissedAt *time.Time `json:"dismissedAt,omitempty" doc:"When it was opened or removed on its device"`
	Silent      bool       `json:"silent,omitempty" doc:"True when no other device shows a message for it, because a rule only collects it, or because it made no sound on its own one and holds no one-time code"`

	Code string `json:"code,omitempty" doc:"The one-time code in its text, without spaces, so that an app can offer to copy it"`

	NotificationOffer

	ChatID string             `json:"chatId,omitempty" format:"uuid" doc:"The same for all lines of one chat, until the chat is opened or removed on its device. Only its device knows which lines belong together, so other notifications have none"`
	CopyOf string             `json:"copyOf,omitempty" format:"uuid" doc:"The first notification about the same message, when another device or another copy of the app showed it before. It can be deleted already"`
	AlsoOn []NotificationCopy `json:"alsoOn,omitempty" doc:"The other notifications about the same message, on other devices or from another copy of the app"`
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
	ChannelID    string   `json:"channelId,omitempty" doc:"What Android calls the channel of its app"`
	ChannelName  string   `json:"channelName,omitempty" doc:"The name of the channel as the settings of Android show it. A device may leave it out when it knows only the id"`
	Category     string   `json:"category,omitempty" doc:"What Android calls its category, such as call, alarm or msg"`
	PostedAt     string   `json:"postedAt" doc:"RFC 3339, by the clock of the device"`
	Distinct     bool     `json:"distinct,omitempty" doc:"True for one message of a conversation, where the same text twice is two messages"`
	Dismissed    bool     `json:"dismissed,omitempty" doc:"True when it was already removed on the device"`
	ShownAs      string   `json:"shownAs,omitempty" doc:"Stays the same as long as the device shows one entry for it, such as a chat. At most 64 characters, a longer one is ignored"`
	Silent       bool     `json:"silent,omitempty" doc:"True when it made no sound on the device. The hub stores it and tells nobody"`
	Update       bool     `json:"update,omitempty" doc:"True when the app only changed the text of what is shown, such as the time until a delivery"`

	Answerable bool             `json:"answerable,omitempty" doc:"True when it has a field for an answer, and the owner lets other devices use it"`
	Buttons    []MirroredButton `json:"buttons,omitempty" doc:"Its own buttons that other devices may press. The hub keeps the first five, and leaves out one with a title of more than 100 characters"`
}

type MirroredButton struct {
	_        struct{} `json:"-" additionalProperties:"true"`
	Title    string   `json:"title"`
	Harmless bool     `json:"harmless,omitempty" doc:"True when its app says that it only marks, files or mutes"`
}

type MirrorBatch struct {
	_         struct{}          `json:"-" additionalProperties:"true"`
	QueueID   string            `json:"queueId" format:"uuid" doc:"Names the queue that the sequences belong to. A device that starts counting again makes a new one"`
	SentAt    time.Time         `json:"sentAt" doc:"The time of this request, by the clock of the device"`
	Remaining int               `json:"remaining" minimum:"0" doc:"How many wait on the device after these"`
	Items     []MirrorBatchItem `json:"items" nullable:"false" maxItems:"100" doc:"Oldest first. A text that is too long is cut. An empty list only reports the state"`

	State        string     `json:"state,omitempty" doc:"Whether the device gets to see its notifications: ok, no-access or reader-failed"`
	LeftOut      int64      `json:"leftOut,omitempty" minimum:"0" doc:"How many notifications of this queue will never be sent, because they were too old or too many"`
	WaitingSince *time.Time `json:"waitingSince,omitempty" doc:"When the oldest one that still waits was stored, by the clock of the device"`
	CodesHidden  bool       `json:"codesHidden,omitempty" doc:"True when the system of the device hides the text of one-time codes from tsynapse, and codes are missed because of it: the device has a SIM card, and its owner did not say that codes stay there"`
}

type NotificationSender struct {
	DeviceID     string     `json:"deviceId"`
	State        string     `json:"state" enum:"ok,off,no-access,reader-failed"`
	StateSince   time.Time  `json:"stateSince"`
	Waiting      int64      `json:"waiting" doc:"How many waited on the device after its last request"`
	WaitingSince *time.Time `json:"waitingSince,omitempty"`
	LeftOut      int64      `json:"leftOut" doc:"How many were never sent. Zero again when 14 days pass without another one"`
	LeftOutSince *time.Time `json:"leftOutSince,omitempty"`
	LastShownAt  *time.Time `json:"lastShownAt,omitempty" doc:"When its last notification was shown"`
	LastHeardAt  time.Time  `json:"lastHeardAt"`
	CodesHidden  bool       `json:"codesHidden,omitempty" doc:"True when one-time codes that arrive on the device do not reach the hub, because its system hides them from tsynapse"`
}

type NotificationSenderList struct {
	Items []NotificationSender `json:"items" nullable:"false"`
}

type MirrorBatchInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     MirrorBatch
}

type MirrorBatchOutcome struct {
	Sequence       int64  `json:"sequence"`
	Outcome        string `json:"outcome" enum:"stored,duplicate,blocked,refused"`
	NotificationID string `json:"notificationId,omitempty"`
	Reason         string `json:"reason,omitempty" doc:"Why it was refused. Sending it again does not help" translate:"yes"`
}

type MirrorBatchResult struct {
	LastSequence int64                `json:"lastSequence" doc:"Everything up to this one is settled, and the device can forget it"`
	Results      []MirrorBatchOutcome `json:"results" nullable:"false"`
}

type NotificationPage struct {
	core.Page[Notification]
	Known string   `json:"known,omitempty" doc:"What this page holds. Whoever sends it along when asking for the same page again gets only what is new or changed"`
	Order []string `json:"order,omitempty" nullable:"false" doc:"Only when known was sent: the ids of all notifications of this page, the last shown first. What is not among the items is as it was"`
}

type ListInput struct {
	core.PageInput
	Known     string    `query:"known" maxLength:"1000" doc:"The known of the last answer. The items hold only what is new or changed since then"`
	DeviceIDs []string  `query:"deviceId,explode" maxItems:"50"`
	Platform  string    `query:"platform" enum:"android,windows,macos,linux,ios"`
	AppID     string    `query:"appId" maxLength:"255"`
	Search    string    `query:"search" maxLength:"200"`
	Since     time.Time `query:"since"`
	Until     time.Time `query:"until"`
	Open      bool      `query:"open" doc:"Only those that were not opened or removed on their device"`
}

type PathInput struct {
	NotificationID string `path:"notificationId" format:"uuid"`
}

type NotificationDeletionInput struct {
	Body struct {
		NotificationIDs []string `json:"notificationIds" minItems:"1" maxItems:"500" nullable:"false" format:"uuid" doc:"One that does not exist any more is passed over"`
	}
}

type NotificationRule struct {
	ID           string    `json:"id" format:"uuid"`
	Kind         string    `json:"kind" enum:"app,text,channel"`
	Pattern      string    `json:"pattern" doc:"The id of the app, also for a channel, or the text"`
	ChannelID    string    `json:"channelId,omitempty" doc:"The channel of the app that a rule of the kind channel blocks"`
	ChannelName  string    `json:"channelName,omitempty"`
	AppName      string    `json:"appName,omitempty" doc:"The name of the app of the rule, when the hub knows it"`
	DeviceID     string    `json:"deviceId,omitempty" doc:"Absent when the rule covers every device"`
	WithText     string    `json:"withText,omitempty" doc:"Only messages of the app or the channel with this text. Absent when all are meant"`
	OnlyCollects bool      `json:"onlyCollects,omitempty" doc:"True when the hub still keeps such a notification, and only shows no message for it on other devices"`
	CreatedAt    time.Time `json:"createdAt"`
}

type CreateNotificationRuleInput struct {
	Body struct {
		Kind         string `json:"kind" enum:"app,text,channel"`
		Pattern      string `json:"pattern" minLength:"1" maxLength:"200" doc:"The id of the app, also for a channel, or the text"`
		ChannelID    string `json:"channelId,omitempty" maxLength:"255" doc:"Only for the kind channel, and needed there: the channelId of a notification"`
		ChannelName  string `json:"channelName,omitempty" maxLength:"255" doc:"The name of the channel, to show it with the rule"`
		DeviceID     string `json:"deviceId,omitempty" maxLength:"64"`
		WithText     string `json:"withText,omitempty" maxLength:"200" doc:"Only for the kinds app and channel: cover only their messages with this text"`
		OnlyCollects bool   `json:"onlyCollects,omitempty" doc:"True when the hub still keeps such a notification, and only shows no message for it on other devices. The same rule again with another value changes it"`
	}
}

type RulePathInput struct {
	RuleID string `path:"ruleId" format:"uuid"`
}

type SummaryApp struct {
	Platform   string `json:"platform" enum:"android,windows,macos,linux,ios"`
	AppID      string `json:"appId"`
	AppName    string `json:"appName,omitempty"`
	IconURL    string `json:"iconUrl,omitempty" format:"uri"`
	Sent       bool   `json:"sent" doc:"True when an agent may read its notifications for a summary. One with a code, a password or news of money is left out all the same"`
	LeftOutFor string `json:"leftOutFor,omitempty" enum:"money,unchecked,unlisted" doc:"Why it is left out unless the owner says otherwise. money: a bank or a wallet, which is never sent. unchecked: an Android app that the hub did not find out about at Google Play yet. unlisted: an Android app that Google Play does not list"`
}

type SummaryAppList struct {
	Items []SummaryApp `json:"items" nullable:"false"`
}

type ChooseSummaryAppInput struct {
	Body struct {
		Platform string `json:"platform" enum:"android,windows,macos,linux,ios"`
		AppID    string `json:"appId" minLength:"1" maxLength:"255"`
		Sent     bool   `json:"sent"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.ServedUntil("2027-06-30", core.Operation("mirror-notification", http.MethodPost, "/devices/{deviceId}/notifications", tag, "Mirror a notification from the calling device", http.StatusOK)), s.mirror)
	huma.Register(api, batchOperation(api), s.mirrorBatch)
	huma.Register(api, core.Operation("remove-notifications", http.MethodPost, "/devices/{deviceId}/notification-removals", tag, "Say which notifications were opened or removed on the calling device", http.StatusNoContent), s.remove)
	s.registerAnswers(api)
	s.registerChat(api)
	s.registerUnopened(api)
	s.registerTextMessages(api)
	huma.Register(api, core.Operation("list-notifications", http.MethodGet, "/notifications", tag, "List mirrored notifications, the last shown first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("get-notification", http.MethodGet, "/notifications/{notificationId}", tag, "Read a mirrored notification", http.StatusOK), s.get)
	huma.Register(api, core.Operation("delete-notification", http.MethodDelete, "/notifications/{notificationId}", tag, "Delete a mirrored notification", http.StatusNoContent), s.delete)
	huma.Register(api, core.Operation("delete-notifications", http.MethodPost, "/notification-deletions", tag, "Delete several mirrored notifications at once", http.StatusNoContent), s.deleteTogether)
	huma.Register(api, core.Operation("list-notification-senders", http.MethodGet, "/notification-senders", tag, "List the devices that send their notifications, and whether they still can", http.StatusOK), s.listSenders)
	huma.Register(api, core.Operation("list-notification-rules", http.MethodGet, "/notification-rules", tag, "List the block rules", http.StatusOK), s.listRules)
	huma.Register(api, core.Operation("create-notification-rule", http.MethodPost, "/notification-rules", tag, "Block an app, one of its channels or a text", http.StatusCreated), s.createRule)
	huma.Register(api, core.Operation("delete-notification-rule", http.MethodDelete, "/notification-rules/{ruleId}", tag, "Delete a block rule", http.StatusNoContent), s.deleteRule)
	huma.Register(api, core.Operation("list-notification-summary-apps", http.MethodGet, "/notification-summary-apps", tag, "List the apps that sent notifications, and which of them an agent may sum up", http.StatusOK), s.listSummaryApps)
	huma.Register(api, core.Operation("choose-notification-summary-app", http.MethodPatch, "/notification-summary-apps", tag, "Choose whether an agent may sum up the notifications of an app", http.StatusNoContent), s.chooseSummaryApp)
}

func batchOperation(api huma.API) huma.Operation {
	operation := core.Operation("mirror-notifications", http.MethodPost, "/devices/{deviceId}/notifications/batch", tag, "Mirror up to 100 notifications from the calling device", http.StatusOK)
	operation.Description = "The body may be compressed with gzip. Sending the same batch again stores nothing twice."
	operation.BodyReadTimeout = batchReadTimeout
	operation.Middlewares = huma.Middlewares{unzipped(api)}
	return operation
}
