package core

import (
	"context"
	"time"
)

type NotificationSearch struct {
	DeviceIDs []string
	App       string
	Words     string
	Since     time.Time
	Before    time.Time
	Most      int
}

type NotificationRead struct {
	DeviceID string
	App      string
	From     string
	Chat     string
	Text     string
	PostedAt time.Time
}

type NotificationsRead struct {
	Items      []NotificationRead
	LeftOut    int
	GoesOnFrom time.Time
}

type NotificationReader interface {
	ReadForAgent(ctx context.Context, search NotificationSearch) (NotificationsRead, error)
}
