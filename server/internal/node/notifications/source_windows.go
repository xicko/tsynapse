package notifications

import (
	"errors"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	OnlyTheAppReads = true

	platform    = "windows"
	readerGrace = 3 * time.Second
)

var errNoReader = errors.New("on Windows only the desktop app can read notifications, TSYN_NOTIFICATION_READER is empty")

func findSource(settings config.Node) (source, error) {
	if settings.NotificationReader == "" {
		return nil, errNoReader
	}
	return reader{path: settings.NotificationReader, grace: readerGrace}, nil
}
