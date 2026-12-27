package notifications

import (
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	OnlyTheAppReads = true

	platform    = "windows"
	readerGrace = 3 * time.Second
)

var errNoReader = errors.New("on Windows only the desktop app can read notifications, TSYN_NOTIFICATION_READER is empty")

func findSource(settings config.Node, logger *slog.Logger) (source, error) {
	if settings.NotificationReader == "" {
		return nil, errNoReader
	}
	handled := &handled{folder: spoolFolder(settings), now: clock.Now, logger: logger}
	return reader{path: settings.NotificationReader, grace: readerGrace, handled: handled}, nil
}
