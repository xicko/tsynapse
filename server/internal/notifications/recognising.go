package notifications

import (
	"context"
	"slices"

	"github.com/google/uuid"
)

func (a *announcer) recall(ctx context.Context) error {
	a.recalling.Lock()
	defer a.recalling.Unlock()
	if a.isRecalled {
		return nil
	}
	known, err := a.memory.recall(ctx, a.now())
	if err != nil {
		return err
	}
	for _, one := range known.sharers {
		a.events.remember(one)
	}
	var copies []copied
	var learned []sharer
	for _, one := range known.sightings {
		result := a.events.recall(a.sighting(one.deviceID, one.content, one.id, !one.silent), one.copyOf)
		if one.copyOf == uuid.Nil && result.copyOf != uuid.Nil {
			copies = append(copies, copied{id: one.id, original: result.copyOf})
		}
		learned = append(learned, result.learned...)
	}
	a.keep(ctx, copies, learned)
	a.isRecalled = true
	return nil
}

func (a *announcer) recognise(ctx context.Context, arrived arrivals) (news, originals []arrival) {
	var copies []copied
	var learned []sharer
	var needless []string
	deviceID := arrived.sender.DeviceID
	note := func(seen sighting) noted {
		result := a.events.note(seen)
		learned = append(learned, result.learned...)
		if key, isNeedless := a.events.needlessOn(deviceID, result.event); isNeedless && !slices.Contains(needless, key) {
			needless = append(needless, key)
		}
		return result
	}
	for _, content := range arrived.blocked {
		note(a.sighting(deviceID, content, uuid.Nil, false))
	}
	for _, item := range arrived.items {
		result := note(a.sighting(deviceID, item.content, item.id, !item.dismissed && !item.silent && !item.isUpdate))
		switch {
		case item.isUpdate:
		case result.copyOf != uuid.Nil:
			copies = append(copies, copied{id: item.id, original: result.copyOf})
		case !item.dismissed:
			originals = append(originals, item)
		}
		if result.rings {
			item.event = result.event
			news = append(news, item)
		}
	}
	a.keep(ctx, copies, learned)
	for _, key := range needless {
		a.push.WithdrawFrom(deviceID, key)
	}
	return news, originals
}

func (a *announcer) sighting(deviceID string, content NotificationContent, id uuid.UUID, isLoud bool) sighting {
	return sighting{
		deviceID: deviceID,
		appID:    content.AppID,
		app:      a.aliases.keyOf(content.Platform, content.AppID),
		id:       id,
		words:    wordsOf(content.Title, content.Body),
		postedAt: content.PostedAt,
		isLoud:   isLoud,
	}
}

func (a *announcer) keep(ctx context.Context, copies []copied, learned []sharer) {
	if err := a.memory.keep(ctx, copies, learned, a.now()); err != nil {
		a.logger.Error("what was learned about copies of notifications is not stored", "count", len(copies), "error", err)
	}
}
