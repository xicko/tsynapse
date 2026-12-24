package importer

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	notificationBatch   = 200
	comparedText        = 200
	longestApp          = 255
	longestTitle        = 1000
	longestBody         = 10000
	longestConversation = 1000

	oldAndroid = "android"
)

var notificationFields = []string{
	"type", "tailscaleId", "timestamp", "createdAt", "android.packageName", "android.timestamp", "android.title", "android.titleBig",
	"android.text", "android.bigText", "android.conversationTitle",
}

type notificationKey [sha256.Size]byte

func (r *run) loadNotifications(ctx context.Context, queries *store.Queries) error {
	rows, err := queries.ListNotificationsSince(ctx, r.oldest())
	if err != nil {
		return err
	}
	r.notifications = map[notificationKey]bool{}
	for _, row := range rows {
		r.notifications[keyOf(row.DeviceID, row.AppID, row.PostedAt, row.Title, row.Body)] = true
	}
	return nil
}

func (r *run) oldest() time.Time {
	return r.Now().Add(-r.Options.Retention)
}

func (r *run) takeNotifications(ctx context.Context, section *Section) error {
	batch := []tsync.Notification{}
	flush := func() error {
		err := r.takeBatch(ctx, section, batch)
		batch = batch[:0]
		r.progress(section.Kind, section.Found)
		return err
	}
	err := r.Source.Each(ctx, tsync.Notifications, func(item tsync.Document) error {
		batch = append(batch, item.Notification(r.Options.Zone))
		if len(batch) < notificationBatch {
			return nil
		}
		return flush()
	}, notificationFields...)
	if err != nil {
		return err
	}
	return flush()
}

func (r *run) takeBatch(ctx context.Context, section *Section, batch []tsync.Notification) error {
	draft := section.copy()
	takeAll := func(queries *store.Queries) error {
		for _, item := range batch {
			err := r.take(ctx, draft, item.ID, func() (verdict, error) { return r.takeNotification(ctx, queries, item) })
			if err != nil {
				return err
			}
		}
		return nil
	}
	var err error
	if r.queries == nil {
		err = takeAll(nil)
	} else {
		err = pgx.BeginFunc(ctx, r.Database, func(transaction pgx.Tx) error { return takeAll(store.New(transaction)) })
	}
	if err != nil {
		return err
	}
	*section = *draft
	return nil
}

func (r *run) takeNotification(ctx context.Context, queries *store.Queries, item tsync.Notification) (verdict, error) {
	created := item.CreatedAt
	if created == nil {
		created = item.PostedAt
	}
	app := cut(clean(item.Package), longestApp)
	switch {
	case item.Kind != oldAndroid && item.Kind != "":
		return skipped("tsync has no such kind of notification"), nil
	case app == "":
		return skipped("it does not say which app it is from"), nil
	case created == nil:
		return skipped("it has no time"), nil
	case created.Before(r.oldest()):
		return skipped(fmt.Sprintf("it is older than the %s that tsynapse keeps", daysOf(r.Options.Retention))), nil
	}
	wanted := store.ImportNotificationParams{
		Kind:         kindNotifications,
		SourceID:     item.ID,
		DeviceID:     r.devices.nameOf(item.DeviceID),
		AppID:        app,
		Title:        norm.NFC.String(firstText(longestTitle, item.Title, item.BigTitle)),
		Body:         norm.NFC.String(firstText(longestBody, item.BigText, item.Text)),
		Conversation: norm.NFC.String(firstText(longestConversation, item.Conversation)),
		CreatedAt:    notAfter(created, r.Now()),
	}
	wanted.PostedAt = wanted.CreatedAt
	if item.PostedAt != nil {
		wanted.PostedAt = *item.PostedAt
	}
	wanted.ID = core.IDAt(wanted.CreatedAt)
	key := keyOf(wanted.DeviceID, wanted.AppID, wanted.PostedAt, wanted.Title, wanted.Body)
	outcome := outcomeImported
	if r.notifications[key] {
		outcome = outcomePresent
	}
	r.notifications[key] = true
	if queries == nil {
		return verdict{outcome: outcome}, nil
	}
	outcome, err := queries.ImportNotification(ctx, wanted)
	return verdict{outcome: outcome}, err
}

func keyOf(deviceID, appID string, postedAt time.Time, title, body string) notificationKey {
	return sha256.Sum256(fmt.Appendf(nil, "%q", []string{
		deviceID, strings.ToLower(appID), postedAt.UTC().Format(time.RFC3339Nano), headOf(title), headOf(body),
	}))
}

func headOf(text string) string {
	characters := []rune(text)
	return string(characters[:min(len(characters), comparedText)])
}
