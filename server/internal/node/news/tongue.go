package news

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	deviceRoute = "/devices/%s"
	tongueLasts = time.Minute
)

type tongue struct {
	hub    hub
	ownID  func(ctx context.Context) (string, error)
	logger *slog.Logger

	mutex   sync.Mutex
	known   wording.Language
	askedAt time.Time
}

func newTongue(hub hub, logger *slog.Logger) *tongue {
	return &tongue{hub: hub, ownID: whoAmI(hub), logger: logger}
}

func (t *tongue) spoken(ctx context.Context) wording.Language {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if clock.Since(t.askedAt) < tongueLasts {
		return t.known
	}
	var device struct {
		Config struct {
			Language string `json:"language"`
		} `json:"config"`
	}
	id, err := t.ownID(ctx)
	if err == nil {
		err = t.hub.Read(ctx, fmt.Sprintf(deviceRoute, id), nil, &device)
	}
	if err != nil {
		t.logger.Debug("the news stay in the language that they had", "error", err)
		return t.known
	}
	t.known, t.askedAt = wording.Nearest(device.Config.Language), time.Now()
	return t.known
}

func say(ctx context.Context, text wording.Text) string {
	return text.In(wording.OfReader(ctx))
}
