package push

import (
	"context"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const inUseFor = 150 * time.Second

type ActivityInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		InUse bool `json:"inUse" doc:"Somebody works at the calling computer now, and it shows messages. Holds for two and a half minutes, so say it again every minute"`
	}
}

type desks struct {
	mutex sync.Mutex
	until map[string]time.Time
}

func (d *desks) note(deviceID string, inUse bool, now time.Time) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if !inUse {
		delete(d.until, deviceID)
		return
	}
	if d.until == nil {
		d.until = map[string]time.Time{}
	}
	d.until[deviceID] = now.Add(inUseFor)
}

func (d *desks) isAnyInUseExcept(deviceID string, now time.Time) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	for id, until := range d.until {
		if id != deviceID && now.Before(until) {
			return true
		}
	}
	return false
}

func (s *Service) noteActivity(ctx context.Context, input *ActivityInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	s.desks.note(input.DeviceID, input.Body.InUse, s.dependencies.Now())
	return nil, nil
}

func (s *Service) isSeenAtADesk(ctx context.Context, outgoing core.Message) bool {
	if !outgoing.OnComputers || !s.desks.isAnyInUseExcept(outgoing.ExcludeDeviceID, s.dependencies.Now()) {
		return false
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		s.dependencies.Logger.Warn("a message rings although a computer is in use", "key", outgoing.Key, "error", err)
		return false
	}
	return settings.QuietWhileInUse
}
