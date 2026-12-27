package push

import (
	"maps"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	fcmLongestLife = 28 * 24 * time.Hour
	nowOrNever     = "0s"

	channelDefault = "default"
	channelUrgent  = "urgent"
	channelQuiet   = "quiet"

	categoryKey   = "category"
	keyKey        = "key"
	idKey         = "id"
	titleKey      = "title"
	bodyKey       = "body"
	channelKey    = "channel"
	givesWayKey   = "givesWay"
	bundleKey     = "bundle"
	happenedAtKey = "happenedAt"
	endsInKey     = "endsIn"

	appleUrgent      = "10"
	appleConsiderate = "5"
)

type fcmRequest struct {
	Message fcmMessage `json:"message"`
}

type fcmMessage struct {
	Token        string            `json:"token"`
	Notification *fcmNotification  `json:"notification,omitempty"`
	Data         map[string]string `json:"data"`
	Android      fcmAndroid        `json:"android"`
	Apple        *fcmApple         `json:"apns,omitempty"`
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type fcmAndroid struct {
	Priority     string                  `json:"priority"`
	TimeToLive   string                  `json:"ttl"`
	CollapseKey  string                  `json:"collapse_key,omitempty"`
	DirectBootOK bool                    `json:"direct_boot_ok,omitempty"`
	Notification *fcmAndroidNotification `json:"notification,omitempty"`
}

type fcmAndroidNotification struct {
	ChannelID string `json:"channel_id"`
	Tag       string `json:"tag"`
	EventTime string `json:"event_time,omitempty"`
}

type fcmApple struct {
	Headers map[string]string `json:"headers"`
	Payload map[string]any    `json:"payload,omitempty"`
}

func newFCMMessage(token string, outgoing message, now time.Time) fcmMessage {
	made := fcmMessage{
		Token:        token,
		Notification: &fcmNotification{Title: outgoing.title(), Body: outgoing.body()},
		Data:         maps.Clone(outgoing.Data),
		Android:      newFCMAndroid(outgoing, now),
		Apple: &fcmApple{
			Headers: map[string]string{
				"apns-priority":    appleConsiderate,
				"apns-collapse-id": shortKey(outgoing.Key),
				"apns-expiration":  strconv.FormatInt(outgoing.ExpiresAt.Unix(), 10),
			},
		},
	}
	if made.Data == nil {
		made.Data = map[string]string{}
	}
	made.Data[categoryKey] = string(outgoing.Category)
	made.Android.Notification = &fcmAndroidNotification{ChannelID: channelOf(outgoing), Tag: outgoing.Key}
	if !outgoing.HappenedAt.IsZero() {
		made.Android.Notification.EventTime = outgoing.HappenedAt.UTC().Format(time.RFC3339Nano)
	}
	if outgoing.Urgent {
		made.Apple.Headers["apns-priority"] = appleUrgent
		made.Apple.Payload = map[string]any{"aps": map[string]string{"sound": "default"}}
	}
	return made
}

func newFCMDataMessage(token string, outgoing message, now time.Time) fcmMessage {
	data := map[string]string{}
	maps.Copy(data, outgoing.Data)
	maps.Copy(data, map[string]string{
		categoryKey: string(outgoing.Category),
		keyKey:      outgoing.Key,
		idKey:       outgoing.id,
		titleKey:    outgoing.title(),
		bodyKey:     outgoing.body(),
		channelKey:  channelOf(outgoing),
	})
	if outgoing.GivesWay {
		data[givesWayKey] = "true"
	}
	if outgoing.Bundle != "" {
		data[bundleKey] = outgoing.Bundle
	}
	if !outgoing.HappenedAt.IsZero() {
		data[happenedAtKey] = strconv.FormatInt(outgoing.HappenedAt.UnixMilli(), 10)
	}
	if !outgoing.EndsAt.IsZero() {
		data[endsInKey] = endsIn(outgoing, now)
	}
	return fcmMessage{Token: token, Data: data, Android: newFCMAndroid(outgoing, now)}
}

func newFCMSignal(token string, outgoing message, now time.Time) fcmMessage {
	made := fcmMessage{Token: token, Data: outgoing.Data, Android: newFCMAndroid(outgoing, now)}
	if outgoing.Category == core.CategoryAgentsAtWork {
		made.Data = maps.Clone(outgoing.Data)
		made.Data[endsInKey] = endsIn(outgoing, now)
		return made
	}
	if outgoing.Category != core.CategoryNudge || isAbout(outgoing, core.NudgeFiles) {
		made.Android.CollapseKey = string(outgoing.Category)
	}
	made.Android.DirectBootOK = outgoing.Category == core.CategoryBeforeUnlock
	return made
}

func endsIn(outgoing message, now time.Time) string {
	return strconv.FormatInt(max(outgoing.EndsAt.Sub(now), time.Second).Milliseconds(), 10)
}

func newFCMAndroid(outgoing message, now time.Time) fcmAndroid {
	left := max(min(outgoing.ExpiresAt.Sub(now), fcmLongestLife), time.Second)
	made := fcmAndroid{Priority: "NORMAL", TimeToLive: strconv.FormatInt(int64(left/time.Second), 10) + "s"}
	if outgoing.Urgent {
		made.Priority = "HIGH"
	}
	return made
}

func channelOf(outgoing message) string {
	switch {
	case outgoing.Urgent:
		return channelUrgent
	case outgoing.Quiet:
		return channelQuiet
	default:
		return channelDefault
	}
}
