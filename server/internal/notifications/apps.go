package notifications

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	platformAndroid = "android"
	webAppSuffix    = ".webapk"

	appQueueSize    = 256
	appRecheckAfter = 7 * 24 * time.Hour
	appRetryAfter   = 15 * time.Minute
)

var (
	packageName   = regexp.MustCompile(`^[A-Za-z]\w*(\.[A-Za-z]\w*)+$`)
	clonedPackage = regexp.MustCompile(`^(.+)[._-]([0-9a-fA-F]{8,64})$`)
)

func baseAppID(platform, appID string) string {
	parts := clonedPackage.FindStringSubmatch(appID)
	if platform != platformAndroid || parts == nil {
		return appID
	}
	base, suffix := parts[1], parts[2]
	if !isHash(suffix) || !packageName.MatchString(base) || strings.HasSuffix(base, webAppSuffix) {
		return appID
	}
	return baseAppID(platform, base)
}

func isHash(suffix string) bool {
	if !strings.ContainsAny(suffix, "0123456789") {
		return false
	}
	return strings.ContainsAny(suffix, "abcdefABCDEF") || !startsWithDate(suffix)
}

func startsWithDate(digits string) bool {
	date, err := time.Parse("20060102", digits[:8])
	return err == nil && date.Year() >= 2000 && date.Year() < 2100
}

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

func (d *appDirectory) run(ctx context.Context) {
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
	if findErr != nil {
		recheckAfter = appRetryAfter
	}
	saved := store.SaveAppParams{AppID: appID, AppName: details.Name, RecheckAt: d.now().Add(recheckAfter)}
	if details.IconURL != "" {
		saved.IconUrl = &details.IconURL
	}
	if err := d.queries.SaveApp(ctx, saved); err != nil {
		return errors.Join(findErr, fmt.Errorf("write the app cache: %w", err))
	}
	return findErr
}
