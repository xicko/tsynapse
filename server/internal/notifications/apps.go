package notifications

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	platformAndroid = "android"

	appQueueSize    = 256
	appRecheckAfter = 7 * 24 * time.Hour
	appRetryAfter   = 15 * time.Minute
)

var packageName = regexp.MustCompile(`^[A-Za-z]\w*(\.[A-Za-z]\w*)+$`)

type appStore interface {
	Find(ctx context.Context, appID string) (appDetails, error)
}

type appDirectory struct {
	queries *store.Queries
	store   appStore
	logger  *slog.Logger
	now     func() time.Time
	queue   chan string
	mutex   sync.Mutex
	waiting map[string]struct{}
}

func newAppDirectory(queries *store.Queries, appStore appStore, logger *slog.Logger, now func() time.Time) *appDirectory {
	return &appDirectory{
		queries: queries,
		store:   appStore,
		logger:  logger,
		now:     now,
		queue:   make(chan string, appQueueSize),
		waiting: map[string]struct{}{},
	}
}

func (d *appDirectory) refresh(platform, appID string) {
	if platform != platformAndroid || !packageName.MatchString(appID) {
		return
	}
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if _, found := d.waiting[appID]; found {
		return
	}
	select {
	case d.queue <- appID:
		d.waiting[appID] = struct{}{}
	default:
	}
}

func (d *appDirectory) refreshUnchecked(ctx context.Context) {
	appIDs, err := d.queries.ListUncheckedApps(ctx, store.ListUncheckedAppsParams{Now: d.now(), RowLimit: appQueueSize})
	if err != nil {
		if ctx.Err() == nil {
			d.logger.Error("list the apps that were never looked up", "error", err)
		}
		return
	}
	for _, appID := range appIDs {
		d.refresh(platformAndroid, appID)
	}
}

func (d *appDirectory) run(ctx context.Context) {
	d.refreshUnchecked(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case appID := <-d.queue:
			if err := d.lookUp(ctx, appID); err != nil && ctx.Err() == nil {
				d.logger.Warn("look up an app", "app", appID, "error", err)
			}
			d.finish(appID)
		}
	}
}

func (d *appDirectory) finish(appID string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	delete(d.waiting, appID)
}

func (d *appDirectory) lookUp(ctx context.Context, appID string) error {
	current, err := d.queries.IsAppCurrent(ctx, store.IsAppCurrentParams{AppID: appID, Now: d.now()})
	if err != nil {
		return fmt.Errorf("read the app cache: %w", err)
	}
	if current {
		return nil
	}
	details, findErr := d.store.Find(ctx, appID)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	recheckAfter := appRecheckAfter
	if errors.Is(findErr, errAppNotFound) {
		findErr = nil
	}
	saved := store.SaveAppParams{AppID: appID, AppName: details.Name, Category: &details.Category, Publisher: &details.Publisher}
	if findErr != nil {
		recheckAfter = appRetryAfter
		saved.Category, saved.Publisher = nil, nil
	}
	saved.RecheckAt = d.now().Add(recheckAfter)
	if details.IconURL != "" {
		saved.IconUrl = &details.IconURL
	}
	if err := d.queries.SaveApp(ctx, saved); err != nil {
		return errors.Join(findErr, fmt.Errorf("write the app cache: %w", err))
	}
	return findErr
}
