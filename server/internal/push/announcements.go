package push

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type Announcement struct {
	ID          string            `json:"id" format:"uuid"`
	Key         string            `json:"key" doc:"A newer one with the same key replaces it"`
	Title       string            `json:"title"`
	Body        string            `json:"body"`
	Category    string            `json:"category" doc:"What it is about, like devices, problems or broadcast"`
	Data        map[string]string `json:"data,omitempty" doc:"The ids of what it is about, like deviceId"`
	AnnouncedAt time.Time         `json:"announcedAt"`
}

type spokenTexts struct {
	Title wording.Text `json:"title"`
	Body  wording.Text `json:"body"`
}

func (s *Service) announce(ctx context.Context, id uuid.UUID, outgoing core.Message) (isSaved bool) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.pace.storeLimit)
	defer cancel()
	if err := s.saveAnnouncement(ctx, id, outgoing); err != nil {
		s.dependencies.Logger.Warn("the computers do not show a message", "category", outgoing.Category, "error", err)
		return false
	}
	return true
}

func (s *Service) saveAnnouncement(ctx context.Context, id uuid.UUID, outgoing core.Message) error {
	now := s.dependencies.Now()
	if !outgoing.OnlyPushed {
		return s.queries.DeleteAnnouncements(ctx, store.DeleteAnnouncementsParams{Keys: []string{outgoing.Key}, Now: now})
	}
	about, err := json.Marshal(outgoing.Data)
	if err != nil {
		return fmt.Errorf("write what a message is about: %w", err)
	}
	texts, err := json.Marshal(spokenTexts{Title: outgoing.Title, Body: outgoing.Body})
	if err != nil {
		return fmt.Errorf("write what a message says: %w", err)
	}
	err = s.queries.SaveAnnouncement(ctx, store.SaveAnnouncementParams{
		Key: outgoing.Key, ID: id, Title: outgoing.Title.String(), Body: outgoing.Body.String(), Texts: texts, Category: string(outgoing.Category), Data: about,
		ExceptDevice: outgoing.ExcludeDeviceID, OnlyDevice: outgoing.OnlyDeviceID, AnnouncedAt: now, ExpiresAt: outgoing.ExpiresAt,
	})
	if err != nil {
		return err
	}
	s.dependencies.Events.Publish(events.MessageAnnounced, nil)
	return s.queries.DeleteAnnouncements(ctx, store.DeleteAnnouncementsParams{Keys: []string{}, Now: now})
}

func (s *Service) listAnnouncements(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[Announcement]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	if err := s.noteComputer(ctx, caller.DeviceID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListAnnouncements(ctx, store.ListAnnouncementsParams{
		Before: before, DeviceID: caller.DeviceID, Now: s.dependencies.Now(), RowLimit: int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list announcements: %w", err)
	}
	page := core.NewPage(rows, input.Limit, toAnnouncement, func(row store.PushAnnounced) uuid.UUID { return row.ID })
	language := languageOf(ctx, s.dependencies.Devices, caller.DeviceID)
	for index := range page.Items {
		item, row := &page.Items[index], rows[index]
		if err := json.Unmarshal(row.Data, &item.Data); err != nil {
			return nil, fmt.Errorf("read what a message is about: %w", err)
		}
		texts := spokenTexts{Title: wording.AsIs(row.Title), Body: wording.AsIs(row.Body)}
		if err := json.Unmarshal(row.Texts, &texts); err != nil {
			return nil, fmt.Errorf("read what a message says: %w", err)
		}
		item.Title, item.Body = texts.Title.In(language), texts.Body.In(language)
	}
	return &core.Output[core.Page[Announcement]]{Body: page}, nil
}

func toAnnouncement(row store.PushAnnounced) Announcement {
	return Announcement{ID: row.ID.String(), Key: row.Key, Category: row.Category, AnnouncedAt: row.AnnouncedAt}
}
