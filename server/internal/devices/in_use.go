package devices

import (
	"context"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const inUseFor = 150 * time.Second

type ActivityInput struct {
	PathInput
	Body struct {
		InUse bool `json:"inUse" doc:"Somebody works at the calling computer now, and it shows messages. Holds for two and a half minutes, so say it again every two minutes"`
	}
}

type use struct {
	since time.Time
	until time.Time
}

type uses struct {
	mutex    sync.Mutex
	byDevice map[string]use
}

func (u *uses) note(deviceID string, inUse bool, now time.Time) (hasChanged bool) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	last, isKnown := u.byDevice[deviceID]
	if !inUse {
		delete(u.byDevice, deviceID)
		return isKnown
	}
	if u.byDevice == nil {
		u.byDevice = map[string]use{}
	}
	goesOn := isKnown && now.Before(last.until)
	if !goesOn {
		last.since = now
	}
	last.until = now.Add(inUseFor)
	u.byDevice[deviceID] = last
	return !goesOn
}

func (u *uses) since(deviceID string, now time.Time) *time.Time {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	last, isKnown := u.byDevice[deviceID]
	if !isKnown || !now.Before(last.until) {
		return nil
	}
	return &last.since
}

func (u *uses) all(now time.Time) []string {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	var inUse []string
	for deviceID, last := range u.byDevice {
		if now.Before(last.until) {
			inUse = append(inUse, deviceID)
		}
	}
	return inUse
}

func (u *uses) forgetSilent(now time.Time) []string {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	var silent []string
	for deviceID, last := range u.byDevice {
		if !now.Before(last.until) {
			delete(u.byDevice, deviceID)
			silent = append(silent, deviceID)
		}
	}
	return silent
}

func (s *Service) putActivity(ctx context.Context, input *ActivityInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if s.uses.note(input.DeviceID, input.Body.InUse, s.dependencies.Now()) {
		s.publishUpdate(input.DeviceID)
	}
	return nil, nil
}

func (s *Service) InUse() []string {
	return s.uses.all(s.dependencies.Now())
}

func (s *Service) endSilentUses() {
	for _, deviceID := range s.uses.forgetSilent(s.dependencies.Now()) {
		s.publishUpdate(deviceID)
	}
}
