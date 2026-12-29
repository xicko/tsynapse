package devices

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const longestUptime = 100 * 365 * 24 * time.Hour

var errMoreFreeThanAll = errors.New("more storage is free than the phone has")

type PhoneState struct {
	FreeBytes  int64     `json:"freeBytes" doc:"What an app can still use, as the settings of the phone count it"`
	TotalBytes int64     `json:"totalBytes" doc:"The whole storage inside of the phone"`
	StartedAt  time.Time `json:"startedAt" doc:"Since when it runs without a restart"`
	MeasuredAt time.Time `json:"measuredAt"`
}

type ReportPhoneStateInput struct {
	PathInput
	Body struct {
		FreeBytes     int64 `json:"freeBytes" minimum:"0"`
		TotalBytes    int64 `json:"totalBytes" minimum:"1"`
		UptimeSeconds int64 `json:"uptimeSeconds" minimum:"0" doc:"The time since its last start, also while it slept"`
	}
}

func (s *Service) putPhoneState(ctx context.Context, input *ReportPhoneStateInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if input.Body.FreeBytes > input.Body.TotalBytes {
		return nil, huma.Error422UnprocessableEntity(errMoreFreeThanAll.Error())
	}
	now := s.dependencies.Now()
	uptime := time.Duration(min(input.Body.UptimeSeconds, int64(longestUptime/time.Second))) * time.Second
	stored, err := s.queries.StorePhoneState(ctx, store.StorePhoneStateParams{
		DeviceID:   input.DeviceID,
		FreeBytes:  input.Body.FreeBytes,
		TotalBytes: input.Body.TotalBytes,
		StartedAt:  now.Add(-uptime),
		MeasuredAt: now,
	})
	if err != nil {
		return nil, fmt.Errorf("store the state of a phone: %w", err)
	}
	if stored > 0 {
		s.publishUpdate(input.DeviceID)
	}
	return &core.Empty{}, nil
}

func toPhoneState(row store.GetDeviceRow) *PhoneState {
	if row.PhoneFreeBytes == nil || row.PhoneTotalBytes == nil || row.PhoneStartedAt == nil || row.PhoneMeasuredAt == nil {
		return nil
	}
	return &PhoneState{
		FreeBytes:  *row.PhoneFreeBytes,
		TotalBytes: *row.PhoneTotalBytes,
		StartedAt:  *row.PhoneStartedAt,
		MeasuredAt: *row.PhoneMeasuredAt,
	}
}
