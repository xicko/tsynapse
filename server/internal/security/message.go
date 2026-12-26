package security

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	category  = "devices"
	keyPrefix = "security"
	usefulFor = 3 * 24 * time.Hour
)

func messageAbout(happened []store.SecurityEvent) core.Message {
	message := core.Message{Category: category, Key: keyPrefix, Urgent: true, OnlyPushed: true}
	if len(happened) == 1 {
		only := happened[0]
		message.Title, message.Body = say(only)
		message.Key = strings.TrimSuffix(strings.Join([]string{keyPrefix, only.Kind, only.DeviceID, only.OtherDeviceID}, ":"), ":")
		message.Data = map[string]string{"deviceId": only.DeviceID}
		message.ExcludeDeviceID = only.DeviceID
		if known, isKnown := find(only.Kind); isKnown && known.isUse {
			message.ExcludeDeviceID = only.OtherDeviceID
		}
		return message
	}
	titles := make([]string, 0, len(happened))
	for _, event := range happened {
		title, _ := say(event)
		titles = append(titles, title)
	}
	slices.Sort(titles)
	message.Title = fmt.Sprintf("%d security events", len(happened))
	message.Body = strings.Join(titles, "\n")
	return message
}
