package nodelink

import "time"

const (
	MethodNotificationsMirror      = "notifications.mirror"
	MethodNotificationsMirrorBatch = "notifications.mirrorBatch"
)

type MirroredNotification struct {
	Platform     string    `json:"platform"`
	AppID        string    `json:"appId"`
	AppName      string    `json:"appName,omitempty"`
	Title        string    `json:"title,omitempty"`
	Body         string    `json:"body,omitempty"`
	Conversation string    `json:"conversation,omitempty"`
	PostedAt     time.Time `json:"postedAt"`
	Silent       bool      `json:"silent,omitempty"`
}

type MirroredItem struct {
	Sequence int64                `json:"sequence"`
	Content  MirroredNotification `json:"content"`
}

type MirrorBatch struct {
	QueueID   string         `json:"queueId"`
	SentAt    time.Time      `json:"sentAt"`
	Remaining int            `json:"remaining"`
	Items     []MirroredItem `json:"items"`
	MirrorReport
}

type MirrorReport struct {
	State        string     `json:"state,omitempty"`
	LeftOut      int64      `json:"leftOut,omitempty"`
	WaitingSince *time.Time `json:"waitingSince,omitempty"`
}

type MirrorReceipt struct {
	LastSequence int64 `json:"lastSequence"`
	Refused      int   `json:"refused,omitempty"`
}
